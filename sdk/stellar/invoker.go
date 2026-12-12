package stellar

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	chainselectors "github.com/smartcontractkit/chain-selectors"
	stellarrpc "github.com/stellar/go-stellar-sdk/clients/rpcclient"
	"github.com/stellar/go-stellar-sdk/network"
	protocolrpc "github.com/stellar/go-stellar-sdk/protocols/rpc"
	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/txnbuild"
	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/smartcontractkit/chainlink-stellar/bindings"
	"github.com/smartcontractkit/chainlink-stellar/bindings/scval"
)

const (
	defaultTransactionWindow = 120 * time.Second

	// Stellar transaction status strings.
	txStatusPending = "PENDING"
	txStatusSuccess = "SUCCESS"

	// Restore-footprint resource-fee bump: feeBumpFactor percentage of the
	// preamble's MinResourceFee, floored at minFeeBuffer stroops (parity with
	// chainlink-stellar/deployment/deployer.go).
	feeBumpFactor = 1.25
	minFeeBuffer  = int64(10_000)
)

type SimulationError struct {
	Message             string
	DiagnosticEventsXDR []string
}

func (e *SimulationError) Error() string {
	return "simulate Stellar transaction: " + e.Message
}

// NewInvoker creates the contract invoker used by the Stellar MCMS SDK.
// It follows the same client-plus-signer pattern used by the other MCMS
// families. The deployment framework supplies the RPC client and signer.
func NewInvoker(client *stellarrpc.Client, signer bindings.Signer, selector uint64) (bindings.Invoker, error) {
	chain, exists := chainselectors.StellarChainBySelector(selector)
	if !exists {
		return nil, fmt.Errorf("stellar chain with selector %d does not exist", selector)
	}

	return NewInvokerWithNetworkPassphrase(client, signer, chain.Passphrase)
}

// NewInvokerWithNetworkPassphrase creates an invoker with an explicit network
// passphrase. Deployment frameworks must use this constructor when they hold
// a chain with a custom or local network passphrase.
func NewInvokerWithNetworkPassphrase(client *stellarrpc.Client, signer bindings.Signer, networkPassphrase string) (bindings.Invoker, error) {
	if client == nil {
		return nil, fmt.Errorf("stellar RPC client is nil")
	}
	if signer == nil {
		return nil, fmt.Errorf("stellar signer is nil")
	}
	if networkPassphrase == "" {
		return nil, fmt.Errorf("stellar network passphrase is empty")
	}

	return &rpcInvoker{client: client, signer: signer, networkPassphrase: networkPassphrase}, nil
}

type rpcInvoker struct {
	client            RpcClient
	signer            bindings.Signer
	networkPassphrase string

	// submitMu serializes every write's full lifecycle — sequence fetch
	// through confirmation — so concurrent callers sharing the signer can
	// never build envelopes with the same sequence. Read-only simulations
	// and ledger reads do not take it.
	submitMu sync.Mutex
}

var _ bindings.Invoker = (*rpcInvoker)(nil)

func (i *rpcInvoker) InvokeContract(ctx context.Context, contractID, functionName string, args []xdr.ScVal) (*xdr.ScVal, error) {
	op, err := i.invokeOperation(contractID, functionName, args)
	if err != nil {
		return nil, err
	}
	meta, err := i.submit(ctx, op)
	if err != nil {
		return nil, err
	}

	return returnValue(meta)
}

func (i *rpcInvoker) SimulateContract(ctx context.Context, contractID, functionName string, args []xdr.ScVal) (*xdr.ScVal, error) {
	op, err := i.invokeOperation(contractID, functionName, args)
	if err != nil {
		return nil, err
	}
	result, err := i.simulateCall(ctx, op)
	if err != nil {
		return nil, err
	}
	if result.RestorePreamble != nil {
		// Archived entries block even read-backs; restore them (rent paid by
		// the signer) and re-simulate. The restore is a write, so it takes
		// the same submission lock as every other write.
		i.submitMu.Lock()
		defer i.submitMu.Unlock()
		if err = i.restoreFootprint(ctx, *result.RestorePreamble); err != nil {
			return nil, err
		}
		result, err = i.simulateCall(ctx, op)
		if err != nil {
			return nil, err
		}
		if result.RestorePreamble != nil {
			return nil, fmt.Errorf("unexpected second RestorePreamble after restore")
		}
	}
	if len(result.Results) == 0 || result.Results[0].ReturnValueXDR == nil || *result.Results[0].ReturnValueXDR == "" {
		return nil, errStellarVoidReturn
	}
	var value xdr.ScVal
	if err := xdr.SafeUnmarshalBase64(*result.Results[0].ReturnValueXDR, &value); err != nil {
		return nil, fmt.Errorf("decode simulation return value: %w", err)
	}

	return &value, nil
}

// simulateCall builds a bare transaction around op and simulates it, wrapping
// errors as a contract-call simulation.
func (i *rpcInvoker) simulateCall(ctx context.Context, op txnbuild.Operation) (protocolrpc.SimulateTransactionResponse, error) {
	account, err := i.sourceAccount(ctx)
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, err
	}
	tx, err := i.newTransaction(account, op, txnbuild.MinBaseFee)
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, err
	}
	xdrTx, err := tx.Base64()
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, fmt.Errorf("encode simulation transaction: %w", err)
	}
	result, err := i.client.SimulateTransaction(ctx, protocolrpc.SimulateTransactionRequest{Transaction: xdrTx})
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, fmt.Errorf("simulate Stellar contract call: %w", err)
	}
	if result.Error != "" {
		return protocolrpc.SimulateTransactionResponse{}, fmt.Errorf("simulate Stellar contract call: %s", result.Error)
	}

	return result, nil
}

func (i *rpcInvoker) GetEvents(ctx context.Context, contractID string, startLedger uint32, topics []string) ([]protocolrpc.EventInfo, error) {
	filterTopics := make(protocolrpc.TopicFilter, 0, len(topics)+1)
	for _, topic := range topics {
		// SDK v0.9 SegmentFilter.ScVal takes raw XDR bytes (ScValView).
		scSym := xdr.ScSymbol(topic)
		raw, err := (&xdr.ScVal{Type: xdr.ScValTypeScvSymbol, Sym: &scSym}).MarshalBinary()
		if err != nil {
			return nil, fmt.Errorf("encode topic symbol %q: %w", topic, err)
		}
		filterTopics = append(filterTopics, protocolrpc.SegmentFilter{ScVal: raw})
	}
	wildcard := protocolrpc.WildCardZeroOrMore
	filterTopics = append(filterTopics, protocolrpc.SegmentFilter{Wildcard: &wildcard})
	response, err := i.client.GetEvents(ctx, protocolrpc.GetEventsRequest{
		StartLedger: startLedger,
		Filters: []protocolrpc.EventFilter{{
			EventType:   protocolrpc.EventTypeSet{protocolrpc.EventTypeContract: nil},
			ContractIDs: []string{contractID},
			Topics:      []protocolrpc.TopicFilter{filterTopics},
		}},
	})
	if err != nil {
		return nil, fmt.Errorf("get Stellar events: %w", err)
	}

	return response.Events, nil
}

func (i *rpcInvoker) invokeOperation(contractID, functionName string, args []xdr.ScVal) (*txnbuild.InvokeHostFunction, error) {
	contractBytes, err := strkey.Decode(strkey.VersionByteContract, contractID)
	if err != nil {
		return nil, fmt.Errorf("decode Stellar contract ID: %w", err)
	}
	contractAddress := scval.BuildContractScAddress(contractBytes)
	if contractAddress == nil {
		return nil, fmt.Errorf("build Stellar contract address")
	}

	return &txnbuild.InvokeHostFunction{
		HostFunction: xdr.HostFunction{
			Type: xdr.HostFunctionTypeHostFunctionTypeInvokeContract,
			InvokeContract: &xdr.InvokeContractArgs{
				ContractAddress: *contractAddress,
				FunctionName:    xdr.ScSymbol(functionName),
				Args:            args,
			},
		},
		SourceAccount: i.signer.Address(),
	}, nil
}

func (i *rpcInvoker) sourceAccount(ctx context.Context) (*txnbuild.SimpleAccount, error) {
	key := xdr.LedgerKey{Type: xdr.LedgerEntryTypeAccount, Account: &xdr.LedgerKeyAccount{AccountId: xdr.MustAddress(i.signer.Address())}}
	keyXDR, err := key.MarshalBinaryBase64()
	if err != nil {
		return nil, fmt.Errorf("encode Stellar account key: %w", err)
	}
	response, err := i.client.GetLedgerEntries(ctx, protocolrpc.GetLedgerEntriesRequest{Keys: []string{keyXDR}})
	if err != nil {
		return nil, fmt.Errorf("get Stellar account sequence: %w", err)
	}
	var sequence int64
	if len(response.Entries) > 0 {
		var entry xdr.LedgerEntryData
		entryXDR := response.Entries[0].DataXDR
		if err := xdr.SafeUnmarshalBase64(entryXDR, &entry); err != nil {
			return nil, fmt.Errorf("decode Stellar account entry: %w", err)
		}
		sequence = int64(entry.MustAccount().SeqNum)
	}

	return &txnbuild.SimpleAccount{AccountID: i.signer.Address(), Sequence: sequence}, nil
}

func (i *rpcInvoker) newTransaction(account *txnbuild.SimpleAccount, op txnbuild.Operation, fee int64) (*txnbuild.Transaction, error) {
	return txnbuild.NewTransaction(txnbuild.TransactionParams{
		SourceAccount:        account,
		IncrementSequenceNum: true,
		Operations:           []txnbuild.Operation{op},
		BaseFee:              fee,
		Preconditions:        txnbuild.Preconditions{TimeBounds: txnbuild.NewTimebounds(0, time.Now().Add(defaultTransactionWindow).Unix())},
	})
}

func (i *rpcInvoker) submit(ctx context.Context, op *txnbuild.InvokeHostFunction) (*xdr.TransactionMeta, error) {
	// Hold the write lock from the first sequence fetch through confirmation
	// so siblings sharing the signer cannot collide on the account sequence.
	i.submitMu.Lock()
	defer i.submitMu.Unlock()

	simulation, err := i.simulateTransaction(ctx, op)
	if err != nil {
		return nil, err
	}
	if simulation.RestorePreamble != nil {
		// The preamble lists every archived entry in the footprint; restore
		// them (rent paid by the signer) before submitting the invoke.
		if err = i.restoreFootprint(ctx, *simulation.RestorePreamble); err != nil {
			return nil, err
		}
		simulation, err = i.simulateTransaction(ctx, op)
		if err != nil {
			return nil, err
		}
		if simulation.RestorePreamble != nil {
			// The RPC lists every archived entry in one preamble; a second
			// after a restore means an RPC inconsistency.
			return nil, fmt.Errorf("unexpected second RestorePreamble after restore")
		}
	}
	if simulation.TransactionDataXDR != "" {
		var sorobanData xdr.SorobanTransactionData
		if derr := xdr.SafeUnmarshalBase64(simulation.TransactionDataXDR, &sorobanData); derr != nil {
			return nil, fmt.Errorf("decode Soroban transaction data: %w", derr)
		}
		op.Ext = xdr.TransactionExt{V: 1, SorobanData: &sorobanData}
		if len(simulation.Results) > 0 && simulation.Results[0].AuthXDR != nil {
			op.Auth = make([]xdr.SorobanAuthorizationEntry, len(*simulation.Results[0].AuthXDR))
			for idx, authXDR := range *simulation.Results[0].AuthXDR {
				if aerr := xdr.SafeUnmarshalBase64(authXDR, &op.Auth[idx]); aerr != nil {
					return nil, fmt.Errorf("decode Soroban authorization: %w", aerr)
				}
			}
		}
	}
	fee := simulation.MinResourceFee
	if fee < txnbuild.MinBaseFee {
		fee = txnbuild.MinBaseFee
	}
	account, err := i.sourceAccount(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := i.newTransaction(account, op, fee)
	if err != nil {
		return nil, fmt.Errorf("assemble Stellar transaction: %w", err)
	}

	return i.signSubmitAndWait(ctx, tx)
}

// simulateTransaction builds a bare transaction around op and simulates it,
// wrapping errors as a transaction simulation.
func (i *rpcInvoker) simulateTransaction(ctx context.Context, op txnbuild.Operation) (protocolrpc.SimulateTransactionResponse, error) {
	account, err := i.sourceAccount(ctx)
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, err
	}
	tx, err := i.newTransaction(account, op, txnbuild.MinBaseFee)
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, fmt.Errorf("build Stellar transaction: %w", err)
	}
	txXDR, err := tx.Base64()
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, fmt.Errorf("encode Stellar transaction: %w", err)
	}
	simulation, err := i.client.SimulateTransaction(ctx, protocolrpc.SimulateTransactionRequest{Transaction: txXDR})
	if err != nil {
		return protocolrpc.SimulateTransactionResponse{}, fmt.Errorf("simulate Stellar transaction: %w", err)
	}
	if simulation.Error != "" {
		return protocolrpc.SimulateTransactionResponse{}, &SimulationError{
			Message:             simulation.Error,
			DiagnosticEventsXDR: simulation.EventsXDR,
		}
	}

	return simulation, nil
}

// signSubmitAndWait signs tx, submits it, and polls until it confirms.
func (i *rpcInvoker) signSubmitAndWait(ctx context.Context, tx *txnbuild.Transaction) (*xdr.TransactionMeta, error) {
	hash, err := network.HashTransactionInEnvelope(tx.ToXDR(), i.networkPassphrase)
	if err != nil {
		return nil, fmt.Errorf("hash Stellar transaction: %w", err)
	}
	signature, err := i.signer.SignDecorated(hash[:])
	if err != nil {
		return nil, fmt.Errorf("sign Stellar transaction: %w", err)
	}
	tx, err = tx.AddSignatureDecorated(signature)
	if err != nil {
		return nil, fmt.Errorf("attach Stellar signature: %w", err)
	}
	signedXDR, err := tx.Base64()
	if err != nil {
		return nil, fmt.Errorf("encode signed Stellar transaction: %w", err)
	}
	submitted, err := i.client.SendTransaction(ctx, protocolrpc.SendTransactionRequest{Transaction: signedXDR})
	if err != nil {
		return nil, fmt.Errorf("submit Stellar transaction: %w", err)
	}
	if submitted.Status != txStatusPending && submitted.Status != "DUPLICATE" {
		return nil, fmt.Errorf("submit Stellar transaction: status %s", submitted.Status)
	}
	deadline := time.Now().Add(defaultTransactionWindow)
	for time.Now().Before(deadline) {
		result, err := i.client.GetTransaction(ctx, protocolrpc.GetTransactionRequest{Hash: submitted.Hash})
		if err == nil {
			switch result.Status {
			case txStatusSuccess:
				var meta xdr.TransactionMeta
				if err := xdr.SafeUnmarshalBase64(result.ResultMetaXDR, &meta); err != nil {
					return nil, fmt.Errorf("decode Stellar transaction result: %w", err)
				}

				return &meta, nil
			case "FAILED":
				return nil, fmt.Errorf("stellar transaction failed: %s", submitted.Hash)
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}

	return nil, fmt.Errorf("stellar transaction timed out: %s", submitted.Hash)
}

// restoreFootprint submits a RestoreFootprint transaction from the
// simulation's preamble, which lists every archived entry in the footprint.
// The restore must land before the original transaction retries.
// Callers must hold submitMu (write paths serialize on it).
// Mirrors chainlink-stellar/deployment/deployer.go restoreFootprint.
func (i *rpcInvoker) restoreFootprint(ctx context.Context, preamble protocolrpc.RestorePreamble) error {
	account, err := i.sourceAccount(ctx)
	if err != nil {
		return fmt.Errorf("get Stellar account for restore: %w", err)
	}

	var sorobanData xdr.SorobanTransactionData
	if err = xdr.SafeUnmarshalBase64(preamble.TransactionDataXDR, &sorobanData); err != nil {
		return fmt.Errorf("decode restore preamble Soroban data: %w", err)
	}

	// The resource fee (with its bump) is paid once via
	// SorobanData.ResourceFee; BaseFee stays at the inclusion minimum.
	sorobanData.ResourceFee += xdr.Int64(resourceFeeBump(preamble.MinResourceFee))

	restoreOp := &txnbuild.RestoreFootprint{
		SourceAccount: i.signer.Address(),
		Ext: xdr.TransactionExt{
			V:           1,
			SorobanData: &sorobanData,
		},
	}

	tx, err := i.newTransaction(account, restoreOp, txnbuild.MinBaseFee)
	if err != nil {
		return fmt.Errorf("build Stellar restore transaction: %w", err)
	}

	if _, err := i.signSubmitAndWait(ctx, tx); err != nil {
		return fmt.Errorf("restore archived ledger entries: %w", err)
	}

	return nil
}

// resourceFeeBump returns the stroops added on top of a simulated resource
// fee: the feeBumpFactor percentage, floored at minFeeBuffer.
func resourceFeeBump(minResourceFee int64) int64 {
	bump := feeBumpExtra(minResourceFee, feeBumpFactor)
	if bump < minFeeBuffer {
		return minFeeBuffer
	}

	return bump
}

// feeBumpExtra returns stroops to add on top of minFee for a fee bump factor (>= 1).
func feeBumpExtra(minFee int64, factor float64) int64 {
	if minFee <= 0 {
		return 0
	}
	x := float64(minFee) * (factor - 1.0)
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}

	return int64(math.Ceil(x))
}

var errStellarVoidReturn = fmt.Errorf("stellar void return")

func returnValue(meta *xdr.TransactionMeta) (*xdr.ScVal, error) {
	if meta == nil {
		return nil, errStellarVoidReturn
	}
	switch meta.V {
	case 4: //nolint:mnd // protocol version
		if meta.MustV4().SorobanMeta == nil {
			return nil, errStellarVoidReturn
		}

		return meta.MustV4().SorobanMeta.ReturnValue, nil
	case 3: //nolint:mnd // protocol version
		if meta.MustV3().SorobanMeta == nil {
			return nil, errStellarVoidReturn
		}

		return &meta.MustV3().SorobanMeta.ReturnValue, nil
	default:

		return nil, fmt.Errorf("unsupported Stellar transaction meta version: %d", meta.V)
	}
}
