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
	// through confirmation. MCMS ops run sequentially, so writes through
	// separate invoker instances are not supported; this guards same-invoker
	// callers only.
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
	// Restores and TTL refreshes are writes, so they serialize like every
	// other write; the lock is uncontended because MCMS ops run sequentially.
	i.submitMu.Lock()
	defer i.submitMu.Unlock()
	restored := false
	if result.RestorePreamble != nil {
		// Archived entries block even read-backs; restore them (rent paid by
		// the signer) and re-simulate. The restore is a write, so it takes
		// the same submission lock as every other write.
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
		restored = true
	}
	if err = i.refreshDataTTLs(ctx, result, restored); err != nil {
		return nil, err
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
	// so concurrent callers sharing the invoker cannot collide on the
	// account sequence.
	i.submitMu.Lock()
	defer i.submitMu.Unlock()

	simulation, err := i.simulateTransaction(ctx, op)
	if err != nil {
		return nil, err
	}
	restored := false
	if simulation.RestorePreamble != nil {
		// The preamble lists every archived entry in the footprint; restore
		// them (rent paid by the signer) before submitting the invoke.
		if err = i.restoreFootprint(ctx, *simulation.RestorePreamble); err != nil {
			return nil, err
		}
		if simulation, err = i.simulateTransaction(ctx, op); err != nil {
			return nil, err
		}
		if simulation.RestorePreamble != nil {
			// The RPC lists every archived entry in one preamble; a second
			// after a restore means an RPC inconsistency.
			return nil, fmt.Errorf("unexpected second RestorePreamble after restore")
		}
		restored = true
	}
	// Refresh TTLs of the footprint's data entries (our contracts) so
	// archival stops blocking later ops; no-op for empty or healthy
	// footprints.
	if err = i.refreshDataTTLs(ctx, simulation, restored); err != nil {
		return nil, err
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

// signSubmitAndWait signs tx, submits it, and polls until it confirms. The
// confirmation polls run detached from ctx: an accepted envelope can still
// land and consume its sequence, so caller cancellation must not end the
// wait early. The detached polls carry the transaction window as their own
// deadline, so a stalled RPC cannot hold the write lock past it.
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
	// WithoutCancel strips the caller's deadline too: give the detached
	// polls the transaction window as their own bound.
	waitCtx, cancelWait := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	defer cancelWait()
	for time.Now().Before(deadline) {
		result, err := i.client.GetTransaction(waitCtx, protocolrpc.GetTransactionRequest{Hash: submitted.Hash})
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
		time.Sleep(time.Second)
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

// refreshDataTTLs extends the simulation footprint's contract-data entries to
// MaxEntryTTL-1 when any has less than half the maximum left, or always after
// a restore (which lands entries at the network-minimum TTL). Instance and
// code entries are excluded — the deployer keeps the contracts themselves
// alive. No-op for empty or fully healthy footprints. Callers must hold
// submitMu.
func (i *rpcInvoker) refreshDataTTLs(ctx context.Context, simulation protocolrpc.SimulateTransactionResponse, restored bool) error {
	allKeys, err := footprintKeys(simulation)
	if err != nil {
		return err
	}
	keys := dataEntryKeys(allKeys)
	if len(keys) == 0 {
		return nil
	}
	latest, err := i.client.GetLatestLedger(ctx)
	if err != nil {
		return fmt.Errorf("get latest ledger: %w", err)
	}
	keyXDRs := make([]string, len(keys))
	for idx, k := range keys {
		encoded, encErr := k.MarshalBinaryBase64()
		if encErr != nil {
			return fmt.Errorf("encode ledger key: %w", encErr)
		}
		keyXDRs[idx] = encoded
	}
	resp, err := i.client.GetLedgerEntries(ctx, protocolrpc.GetLedgerEntriesRequest{Keys: keyXDRs})
	if err != nil {
		return fmt.Errorf("read data entry TTLs: %w", err)
	}
	liveUntil := make(map[string]uint32, len(resp.Entries))
	for _, e := range resp.Entries {
		if e.LiveUntilLedgerSeq != nil {
			liveUntil[e.KeyXDR] = *e.LiveUntilLedgerSeq
		}
	}
	var extendKeys []xdr.LedgerKey
	var remaining []int64
	for idx, k := range keyXDRs {
		lu, ok := liveUntil[k]
		if !ok {
			continue // no TTL ledger entry: nothing to extend
		}
		extendKeys = append(extendKeys, keys[idx])
		remaining = append(remaining, int64(lu)-int64(latest.Sequence))
	}
	if len(extendKeys) == 0 {
		return nil
	}
	maxTTL, err := i.maxEntryTTL(ctx)
	if err != nil {
		return err
	}
	if !restored {
		belowHalf := false
		for _, r := range remaining {
			if r < int64(maxTTL)/2 {
				belowHalf = true
				break
			}
		}
		if !belowHalf {
			return nil
		}
	}
	// ExtendTo is relative to the current ledger and must stay below
	// MaxEntryTtl (deployer parity: deployment/ttl.go ExtendTTLToMax).
	return i.extendDataTTLs(ctx, extendKeys, maxTTL-1)
}

// dataEntryKeys filters footprint keys down to persistent contract-data
// entries, excluding contract instance and code entries.
func dataEntryKeys(keys []xdr.LedgerKey) []xdr.LedgerKey {
	var data []xdr.LedgerKey
	for _, k := range keys {
		if k.Type != xdr.LedgerEntryTypeContractData || k.ContractData == nil {
			continue
		}
		if k.ContractData.Key.Type == xdr.ScValTypeScvLedgerKeyContractInstance {
			continue
		}
		data = append(data, k)
	}

	return data
}

// footprintKeys decodes the simulation's Soroban data footprint (read-only and
// read-write ledger keys); empty when the simulation carries no data.
func footprintKeys(simulation protocolrpc.SimulateTransactionResponse) ([]xdr.LedgerKey, error) {
	if simulation.TransactionDataXDR == "" {
		return nil, nil
	}
	var data xdr.SorobanTransactionData
	if err := xdr.SafeUnmarshalBase64(simulation.TransactionDataXDR, &data); err != nil {
		return nil, fmt.Errorf("decode simulation Soroban data: %w", err)
	}
	keys := make([]xdr.LedgerKey, 0, len(data.Resources.Footprint.ReadOnly)+len(data.Resources.Footprint.ReadWrite))
	keys = append(keys, data.Resources.Footprint.ReadOnly...)
	keys = append(keys, data.Resources.Footprint.ReadWrite...)

	return keys, nil
}

// maxEntryTTL reads the network's maximum entry TTL from the state archival
// config setting (deployer parity: deployment/ttl.go MaxEntryTTL).
func (i *rpcInvoker) maxEntryTTL(ctx context.Context) (uint32, error) {
	key := xdr.LedgerKey{
		Type:          xdr.LedgerEntryTypeConfigSetting,
		ConfigSetting: &xdr.LedgerKeyConfigSetting{ConfigSettingId: xdr.ConfigSettingIdConfigSettingStateArchival},
	}
	keyXDR, err := key.MarshalBinaryBase64()
	if err != nil {
		return 0, fmt.Errorf("encode state archival key: %w", err)
	}
	resp, err := i.client.GetLedgerEntries(ctx, protocolrpc.GetLedgerEntriesRequest{Keys: []string{keyXDR}})
	if err != nil {
		return 0, fmt.Errorf("fetch state archival settings: %w", err)
	}
	if len(resp.Entries) == 0 {
		return 0, fmt.Errorf("state archival settings not found")
	}
	var entry xdr.LedgerEntryData
	if err := xdr.SafeUnmarshalBase64(resp.Entries[0].DataXDR, &entry); err != nil {
		return 0, fmt.Errorf("decode state archival settings: %w", err)
	}
	cs, ok := entry.GetConfigSetting()
	if !ok || cs.StateArchivalSettings == nil {
		return 0, fmt.Errorf("state archival settings missing from config setting entry")
	}

	return uint32(cs.StateArchivalSettings.MaxEntryTtl), nil
}

// extendDataTTLs submits one ExtendFootprintTtl transaction lifting keys to
// extendTo ledgers from the current ledger (a floor: longer-lived entries are
// untouched). Callers must hold submitMu. Mirrors deployment/ttl.go extendTTL.
func (i *rpcInvoker) extendDataTTLs(ctx context.Context, keys []xdr.LedgerKey, extendTo uint32) error {
	account, err := i.sourceAccount(ctx)
	if err != nil {
		return err
	}
	draftData := xdr.SorobanTransactionData{
		Resources: xdr.SorobanResources{Footprint: xdr.LedgerFootprint{ReadOnly: keys}},
	}
	draft, err := i.newTransaction(account, &txnbuild.ExtendFootprintTtl{
		ExtendTo:      extendTo,
		SourceAccount: i.signer.Address(),
		Ext:           xdr.TransactionExt{V: 1, SorobanData: &draftData},
	}, txnbuild.MinBaseFee)
	if err != nil {
		return fmt.Errorf("build draft extend transaction: %w", err)
	}
	draftXDR, err := draft.Base64()
	if err != nil {
		return fmt.Errorf("encode draft extend transaction: %w", err)
	}
	simulation, err := i.client.SimulateTransaction(ctx, protocolrpc.SimulateTransactionRequest{Transaction: draftXDR})
	if err != nil {
		return fmt.Errorf("simulate extend transaction: %w", err)
	}
	if simulation.Error != "" {
		return fmt.Errorf("simulate extend transaction: %s", simulation.Error)
	}

	var sorobanData xdr.SorobanTransactionData
	if err = xdr.SafeUnmarshalBase64(simulation.TransactionDataXDR, &sorobanData); err != nil {
		return fmt.Errorf("decode extend Soroban data: %w", err)
	}
	// The resource fee (with its bump) is paid once via
	// SorobanData.ResourceFee; BaseFee stays at the inclusion minimum.
	sorobanData.ResourceFee += xdr.Int64(resourceFeeBump(simulation.MinResourceFee))

	// newTransaction mutates the supplied account (IncrementSequenceNum) and
	// the draft was only simulated, so fetch a fresh sequence for the real tx.
	if account, err = i.sourceAccount(ctx); err != nil {
		return err
	}
	tx, err := i.newTransaction(account, &txnbuild.ExtendFootprintTtl{
		ExtendTo:      extendTo,
		SourceAccount: i.signer.Address(),
		Ext:           xdr.TransactionExt{V: 1, SorobanData: &sorobanData},
	}, txnbuild.MinBaseFee)
	if err != nil {
		return fmt.Errorf("build Stellar extend transaction: %w", err)
	}

	if _, err = i.signSubmitAndWait(ctx, tx); err != nil {
		return fmt.Errorf("extend ledger entry TTLs: %w", err)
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
