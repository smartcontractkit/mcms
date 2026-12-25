package solana

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/smartcontractkit/mcms/sdk"

	"github.com/ethereum/go-ethereum/common"

	"github.com/gagliardetto/solana-go"
	computebudget "github.com/gagliardetto/solana-go/programs/compute-budget"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/jsonrpc"

	"github.com/smartcontractkit/chainlink-ccip/chains/solana/gobindings/v0_1_1/mcm"
	"github.com/smartcontractkit/chainlink-ccip/chains/solana/gobindings/v0_1_1/timelock"
	"github.com/smartcontractkit/chainlink-ccip/chains/solana/utils/fees"
)

const (
	// FIXME: should we reuse these from sdk/evm/utils or duplicate them here?
	SignatureVOffset    = 27
	SignatureVThreshold = 2
)

func FindSignerPDA(programID solana.PublicKey, msigID PDASeed) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("multisig_signer"), msigID[:]}
	return findPDA(programID, seeds)
}

func FindConfigPDA(programID solana.PublicKey, msigID PDASeed) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("multisig_config"), msigID[:]}
	return findPDA(programID, seeds)
}

func FindConfigSignersPDA(programID solana.PublicKey, msigID PDASeed) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("multisig_config_signers"), msigID[:]}
	return findPDA(programID, seeds)
}

func FindRootMetadataPDA(programID solana.PublicKey, msigID PDASeed) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("root_metadata"), msigID[:]}
	return findPDA(programID, seeds)
}

func FindExpiringRootAndOpCountPDA(programID solana.PublicKey, pdaSeed PDASeed) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("expiring_root_and_op_count"), pdaSeed[:]}
	return findPDA(programID, seeds)
}

func FindRootSignaturesPDA(
	programID solana.PublicKey, msigID PDASeed, root common.Hash, validUntil uint32, authority solana.PublicKey,
) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("root_signatures"), msigID[:], root[:], validUntilBytes(validUntil), authority[:]}
	return findPDA(programID, seeds)
}

func FindSeenSignedHashesPDA(
	programID solana.PublicKey, msigID PDASeed, root common.Hash, validUntil uint32,
) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("seen_signed_hashes"), msigID[:], root[:], validUntilBytes(validUntil)}
	return findPDA(programID, seeds)
}

func FindTimelockConfigPDA(
	programID solana.PublicKey, timelockID PDASeed,
) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("timelock_config"), timelockID[:]}
	return findPDA(programID, seeds)
}

func FindTimelockOperationPDA(
	programID solana.PublicKey, timelockID PDASeed, opID [32]byte,
) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("timelock_operation"), timelockID[:], opID[:]}
	return findPDA(programID, seeds)
}

func FindTimelockBypasserOperationPDA(
	programID solana.PublicKey, timelockID PDASeed, opID [32]byte,
) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("timelock_bypasser_operation"), timelockID[:], opID[:]}
	return findPDA(programID, seeds)
}

func FindTimelockSignerPDA(
	programID solana.PublicKey, timelockID PDASeed,
) (solana.PublicKey, error) {
	seeds := [][]byte{[]byte("timelock_signer"), timelockID[:]}
	return findPDA(programID, seeds)
}

func findPDA(programID solana.PublicKey, seeds [][]byte) (solana.PublicKey, error) {
	pda, _, err := solana.FindProgramAddress(seeds, programID)
	if err != nil {
		return solana.PublicKey{}, fmt.Errorf("unable to find %s pda: %w", string(seeds[0]), err)
	}

	return pda, nil
}

func validUntilBytes(validUntil uint32) []byte {
	const uint32Size = 4
	vuBytes := make([]byte, uint32Size)
	binary.LittleEndian.PutUint32(vuBytes, validUntil)

	return vuBytes
}

type mcmInstructionBuilder interface {
	ValidateAndBuild() (*mcm.Instruction, error)
}

type timelockInstructionBuilder interface {
	ValidateAndBuild() (*timelock.Instruction, error)
}

func validateAndBuildSolanaInstruction(instructionBuilder any) (solana.Instruction, error) {
	var err error
	var builtInstruction solana.Instruction

	switch builder := instructionBuilder.(type) {
	case mcmInstructionBuilder:
		builtInstruction, err = builder.ValidateAndBuild()
		if err != nil {
			return nil, fmt.Errorf("unable to validate and build instruction: %w", err)
		}
	case timelockInstructionBuilder:
		builtInstruction, err = builder.ValidateAndBuild()
		if err != nil {
			return nil, fmt.Errorf("unable to validate and build instruction: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported instruction builder: %T", instructionBuilder)
	}

	return builtInstruction, nil
}

type SendAndConfirmFn func(
	ctx context.Context,
	client *rpc.Client,
	auth solana.PrivateKey,
	builder any,
	commitmentType rpc.CommitmentType,
	opts ...sendTransactionOption,
) (string, *rpc.GetTransactionResult, error)

type SendAndConfirmInstructionsFn func(
	ctx context.Context,
	client *rpc.Client,
	auth solana.PrivateKey,
	instructions []solana.Instruction,
	commitmentType rpc.CommitmentType,
	opts ...sendTransactionOption,
) (string, *rpc.GetTransactionResult, error)

// sendAndConfirm contains the default logic for sending and confirming instructions.
func sendAndConfirm(
	ctx context.Context,
	client *rpc.Client,
	auth solana.PrivateKey,
	instructionBuilder any,
	commitmentType rpc.CommitmentType,
	opts ...sendTransactionOption,
) (string, *rpc.GetTransactionResult, error) {
	instruction, err := validateAndBuildSolanaInstruction(instructionBuilder)
	if err != nil {
		return "", nil, fmt.Errorf("unable to validate and build instruction: %w", err)
	}

	return sendAndConfirmInstructions(ctx, client, auth, []solana.Instruction{instruction}, commitmentType, opts...)
}

// sendAndConfirm contains the default logic for sending and confirming instructions.
func sendAndConfirmInstructions(
	ctx context.Context,
	client *rpc.Client,
	auth solana.PrivateKey,
	instructions []solana.Instruction,
	commitmentType rpc.CommitmentType,
	opts ...sendTransactionOption,
) (string, *rpc.GetTransactionResult, error) {
	result, err := sendTransaction(ctx, client, instructions, auth, commitmentType, opts...)
	if err != nil {
		return "", nil, fmt.Errorf("unable to send instruction: %w", err)
	}
	if result.Transaction == nil {
		return "", nil, errors.New("nil transaction in instruction result")
	}

	transaction, err := result.Transaction.GetTransaction()
	if err != nil {
		return "", nil, fmt.Errorf("unable to get transaction from instruction result: %w", err)
	}

	return transaction.Signatures[0].String(), result, nil
}

func chunkIndexes(numItems int, chunkSize int) [][2]int {
	indexes := make([][2]int, 0)

	for i := 0; i < numItems; i += chunkSize {
		end := i + chunkSize
		if end > numItems {
			end = numItems
		}
		indexes = append(indexes, [2]int{i, end})
	}

	return indexes
}

const (
	// maxLegacyTransactionSize is the size cap of a legacy or v0 transaction, signatures included.
	maxLegacyTransactionSize = 1232
	// maxLoadedAccountsDataSize is the cluster cap on the account data a transaction loads (64 MiB). A legacy
	// transaction gets it when it requests no limit; a v1 transaction must request it, since unset means 0.
	maxLoadedAccountsDataSize = 64 * 1024 * 1024
	microLamportsPerLamport   = 1_000_000
	signatureSize             = 64
)

type sendTransactionOptions struct {
	// retries is how many times an RPC call is tried, and how many sends may fail before one is accepted.
	retries int
	// delay is the wait between retried RPC calls and between signature status polls.
	delay time.Duration
	// resendInterval is the wait between two sends of the same signed transaction.
	resendInterval time.Duration
	// preflightRetries is how many sends may fail preflight simulation (other than
	// BlockhashNotFound) before sendTransaction gives up.
	preflightRetries int
	skipPreflight    bool
	computeUnitLimit fees.ComputeUnitLimit
	computeUnitPrice fees.ComputeUnitPrice
	// v1Fallback sends a transaction that does not fit the legacy size cap as a v1 transaction
	// (SIMD-0385, up to 4096 bytes) instead of letting the RPC reject it.
	v1Fallback bool
}

var defaultSendTransactionOptions = func() *sendTransactionOptions {
	retries := getenv("MCMS_SOLANA_MAX_RETRIES", 500, strconv.Atoi) //nolint:mnd
	delay := getenv("MCMS_SOLANA_RETRY_DELAY", 50, strconv.Atoi)    //nolint:mnd
	skipPreflight := getenv("MCMS_SOLANA_SKIP_PREFLIGHT", false, strconv.ParseBool)
	computeUnitPrice := getenv("MCMS_SOLANA_COMPUTE_UNIT_PRICE", 0, strconv.Atoi)

	// FIXME: should default ot 0 like computeUnitPrice above
	// right now we're always setting the compute unit limit to the max; this
	// consumes more gas than we needed. We should either set the compute unit limit
	// based on the output of a simulation, or do not set the limit initially, then
	// handle the "compute unit limits" exceeded error and automatically retry with
	// a higher limit
	// computeUnitLimit := getenv("MCMS_SOLANA_COMPUTE_UNIT_LIMIT", 0, strconv.Atoi)
	computeUnitLimit := getenv("MCMS_SOLANA_COMPUTE_UNIT_LIMIT", computebudget.MAX_COMPUTE_UNIT_LIMIT, strconv.Atoi)
	v1Fallback := getenv("MCMS_SOLANA_TX_V1_FALLBACK", true, strconv.ParseBool)

	resendInterval := getenv("MCMS_SOLANA_RESEND_INTERVAL", 2000, strconv.Atoi)  //nolint:mnd
	preflightRetries := getenv("MCMS_SOLANA_PREFLIGHT_RETRIES", 3, strconv.Atoi) //nolint:mnd

	return &sendTransactionOptions{
		retries:          retries,
		delay:            time.Millisecond * time.Duration(delay),
		resendInterval:   time.Millisecond * time.Duration(resendInterval),
		preflightRetries: preflightRetries,
		skipPreflight:    skipPreflight,
		computeUnitPrice: fees.ComputeUnitPrice(computeUnitPrice),
		computeUnitLimit: fees.ComputeUnitLimit(computeUnitLimit),
		v1Fallback:       v1Fallback,
	}
}

type sendTransactionOption func(*sendTransactionOptions)

func WithRetries(retries int) sendTransactionOption {
	return func(opts *sendTransactionOptions) { opts.retries = retries }
}

func WithDelay(delay time.Duration) sendTransactionOption {
	return func(opts *sendTransactionOptions) {
		opts.delay = delay
	}
}

func WithSkipPreflight(skipPreflight bool) sendTransactionOption {
	return func(opts *sendTransactionOptions) {
		opts.skipPreflight = skipPreflight
	}
}

func WithComputeUnitPrice(price fees.ComputeUnitPrice) sendTransactionOption {
	return func(opts *sendTransactionOptions) {
		opts.computeUnitPrice = price
	}
}

func WithComputeUnitLimit(limit fees.ComputeUnitLimit) sendTransactionOption {
	return func(opts *sendTransactionOptions) {
		opts.computeUnitLimit = limit
	}
}

// WithV1Fallback turns the v1 fallback for oversized transactions on or off (default on, or
// MCMS_SOLANA_TX_V1_FALLBACK).
func WithV1Fallback(enabled bool) sendTransactionOption {
	return func(opts *sendTransactionOptions) {
		opts.v1Fallback = enabled
	}
}

// buildTransaction builds a legacy transaction with the compute budget of the options. When it does not fit the
// legacy size cap and the v1 fallback is on, it builds a v1 transaction (SIMD-0385) instead, with the same compute
// unit limit and priority fee in its inline config, since v1 does not accept ComputeBudget instructions.
func buildTransaction(
	instructions []solana.Instruction,
	blockhash solana.Hash,
	payer solana.PublicKey,
	options *sendTransactionOptions,
) (*solana.Transaction, error) {
	tx, err := solana.NewTransaction(instructions, blockhash, solana.TransactionPayer(payer))
	if err != nil {
		return nil, err
	}
	if options.computeUnitPrice > 0 {
		if err = fees.SetComputeUnitPrice(tx, options.computeUnitPrice); err != nil {
			return nil, fmt.Errorf("failed to set compute unit price: %w", err)
		}
	}
	if options.computeUnitLimit > 0 {
		if err = fees.SetComputeUnitLimit(tx, options.computeUnitLimit); err != nil {
			return nil, fmt.Errorf("failed to set compute unit limit: %w", err)
		}
	}

	legacySize, err := signedTransactionSize(tx)
	if err != nil {
		return nil, err
	}
	if legacySize <= maxLegacyTransactionSize || !options.v1Fallback {
		return tx, nil
	}

	v1Tx, err := solana.NewTransaction(instructions, blockhash,
		solana.TransactionPayer(payer), solana.TransactionV1Config(v1TransactionConfig(options)))
	if err != nil {
		return nil, fmt.Errorf("transaction is %d bytes (legacy cap %d) and does not build as v1: %w",
			legacySize, maxLegacyTransactionSize, err)
	}
	v1Size, err := signedTransactionSize(v1Tx)
	if err != nil {
		return nil, err
	}
	if v1Size > solana.MaxTransactionSizeV1 {
		return nil, fmt.Errorf("transaction is too large: %d bytes as legacy (cap %d) and %d bytes as v1 (cap %d)",
			legacySize, maxLegacyTransactionSize, v1Size, solana.MaxTransactionSizeV1)
	}

	return v1Tx, nil
}

// v1TransactionConfig carries the compute budget of the options into a v1 config. A v1 transaction gets 0 compute
// units and 0 bytes of loaded account data unless it asks for them, so both are always set; with no compute unit
// limit in the options, the cluster maximum is used. The priority fee is the total in lamports, rounded up.
func v1TransactionConfig(options *sendTransactionOptions) solana.TransactionConfig {
	limit := uint32(options.computeUnitLimit)
	if limit == 0 {
		limit = computebudget.MAX_COMPUTE_UNIT_LIMIT
	}
	config := solana.TransactionConfig{}.
		WithComputeUnitLimit(limit).
		WithLoadedAccountsDataSizeLimit(maxLoadedAccountsDataSize)
	if options.computeUnitPrice > 0 {
		microLamports := uint64(options.computeUnitPrice) * uint64(limit)
		config = config.WithPriorityFee((microLamports + microLamportsPerLamport - 1) / microLamportsPerLamport)
	}

	return config
}

// simulateTransaction simulates the instructions as one transaction signed by the signer. It builds the
// transaction like sendTransaction does, so an operation over the legacy size cap is simulated as the v1
// transaction it will be sent as, instead of being rejected by the RPC. As before, no compute budget is set.
func simulateTransaction(
	ctx context.Context,
	client *rpc.Client,
	instructions []solana.Instruction,
	signer solana.PrivateKey,
) (*rpc.SimulateTransactionResponse, error) {
	hashRes, err := client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return nil, err
	}

	options := defaultSendTransactionOptions()
	options.computeUnitLimit = 0
	options.computeUnitPrice = 0
	tx, err := buildTransaction(instructions, hashRes.Value.Blockhash, signer.PublicKey(), options)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Sign(func(solana.PublicKey) *solana.PrivateKey { return &signer }); err != nil {
		return nil, err
	}

	return client.SimulateTransactionWithOpts(ctx, tx, &rpc.SimulateTransactionOpts{Commitment: rpc.CommitmentConfirmed})
}

// signedTransactionSize is the wire size of the transaction once every required signature is added.
func signedTransactionSize(tx *solana.Transaction) (int, error) {
	message, err := tx.Message.MarshalBinary()
	if err != nil {
		return 0, fmt.Errorf("unable to serialize transaction message: %w", err)
	}
	signatures := int(tx.Message.Header.NumRequiredSignatures)
	if tx.Message.GetVersion() == solana.MessageVersionV1 {
		// v1: message followed by the signatures, with no length prefix.
		return len(message) + signatures*signatureSize, nil
	}

	// legacy and v0: compact-u16 signature count (one byte below 128), the signatures, then the message.
	return 1 + signatures*signatureSize + len(message), nil
}

func sendTransaction(
	ctx context.Context,
	rpcClient *rpc.Client,
	instructions []solana.Instruction,
	signerAndPayer solana.PrivateKey,
	commitment rpc.CommitmentType,
	opts ...sendTransactionOption,
) (*rpc.GetTransactionResult, error) {
	var errBlockHash error
	var hashRes *rpc.GetLatestBlockhashResult
	logger := sdk.LoggerFrom(ctx)

	sendTransactionOptions := defaultSendTransactionOptions()
	for _, opt := range opts {
		opt(sendTransactionOptions)
	}

	for range sendTransactionOptions.retries {
		hashRes, errBlockHash = rpcClient.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
		if errBlockHash != nil {
			logger.Infof("GetLatestBlockhash error: %v", errBlockHash)
			time.Sleep(sendTransactionOptions.delay)

			continue
		}

		break
	}
	if errBlockHash != nil {
		logger.Infof("GetLatestBlockhash error after retries: %v", errBlockHash)
		return nil, errBlockHash
	}

	tx, err := buildTransaction(instructions, hashRes.Value.Blockhash, signerAndPayer.PublicKey(), sendTransactionOptions)
	if err != nil {
		return nil, err
	}
	isV1 := tx.Message.GetVersion() == solana.MessageVersionV1
	if isV1 {
		logger.Infof("transaction exceeds the %d-byte legacy cap: sending it as a v1 transaction", maxLegacyTransactionSize)
	}

	// build signers map
	signers := map[solana.PublicKey]solana.PrivateKey{signerAndPayer.PublicKey(): signerAndPayer}
	_, err = tx.Sign(func(pub solana.PublicKey) *solana.PrivateKey {
		priv, ok := signers[pub]
		if !ok {
			logger.Infof("ERROR: Missing signer private key for %s", pub)
		}

		return &priv
	})
	if err != nil {
		return nil, err
	}

	sender := &signedTxSender{
		client:               rpcClient,
		tx:                   tx,
		sig:                  tx.Signatures[0],
		lastValidBlockHeight: hashRes.Value.LastValidBlockHeight,
		minContextSlot:       hashRes.Context.Slot,
		commitment:           commitment,
		opts:                 sendTransactionOptions,
		logger:               logger,
	}
	txsig, err := sender.sendAndConfirm(ctx)
	if err != nil {
		return nil, err
	}

	v := uint64(0)
	if isV1 {
		v = 1 // the RPC refuses to return a v1 transaction unless asked for that version
	}
	var errGetTx error
	var transactionRes *rpc.GetTransactionResult
	txOpts := &rpc.GetTransactionOpts{Commitment: commitment, MaxSupportedTransactionVersion: &v}
	for range sendTransactionOptions.retries {
		transactionRes, errGetTx = rpcClient.GetTransaction(ctx, txsig, txOpts)
		if errGetTx != nil {
			logger.Infof("GetTransaction error: %v", errGetTx)
			time.Sleep(sendTransactionOptions.delay)

			continue
		}

		break
	}
	if errGetTx != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", errGetTx)
	}

	if transactionRes.Meta == nil {
		return nil, fmt.Errorf("transaction meta is nil for transaction %s", txsig)
	}
	if transactionRes.Meta.Err != nil {
		return nil, fmt.Errorf("transaction failed: %+v", transactionRes.Meta)
	}

	return transactionRes, nil
}

// ErrTransactionExpired means that the blockhash of a transaction expired and the transaction did
// not land. The transaction can never land after that, so sending the same instructions again in
// a new transaction is safe.
var ErrTransactionExpired = errors.New("transaction expired without landing")

// signedTxSender sends one signed transaction and waits until it lands.
//
// It never signs the transaction again. A new signature makes a new transaction: if an earlier
// send landed although its response was lost, both transactions could execute, and not every
// instruction is safe to run twice (for example mcm append_signatures). Instead, it resends the
// same signed bytes, which can execute at most once, until the transaction reaches the requested
// commitment or its blockhash expires. This follows the Solana "Retrying transactions" guide and
// Agave's send_and_confirm_transactions_in_parallel client.
type signedTxSender struct {
	client               *rpc.Client
	tx                   *solana.Transaction
	sig                  solana.Signature
	lastValidBlockHeight uint64
	minContextSlot       uint64
	commitment           rpc.CommitmentType
	opts                 *sendTransactionOptions
	logger               sdk.Logger

	firstErr, lastErr error
}

type sendOutcome int

const (
	sendAccepted        sendOutcome = iota // the node accepted the transaction, or it already landed
	sendRetry                              // the result is unknown: resend the same bytes later
	sendPreflightFailed                    // the preflight simulation failed; the node did not forward it
	sendInvalid                            // the node cannot decode or sanitize the transaction
)

// sendAndConfirm returns the signature once the transaction reaches s.commitment.
//
// Each opts.resendInterval it sends the same bytes and checks the block height. Between sends it
// polls the signature status each opts.delay. Until a send is accepted:
//
//   - transient errors (network, rate limits, node unhealthy, BlockhashNotFound from a lagging
//     node) are retried, up to opts.retries sends;
//   - preflight failures are retried up to opts.preflightRetries sends, because a lagging node can
//     miss state that a previous transaction created, and then the simulation error is returned;
//   - an invalid transaction (-32602) returns at once.
//
// When the blockhash expires before the transaction lands, it returns ErrTransactionExpired.
func (s *signedTxSender) sendAndConfirm(ctx context.Context) (solana.Signature, error) {
	accepted := false
	sendAttempts, preflightFailures := 0, 0
	var nextSend time.Time
	for {
		if err := ctx.Err(); err != nil {
			return solana.Signature{}, fmt.Errorf("transaction %s may still land until block height %d: %w",
				s.sig, s.lastValidBlockHeight, err)
		}

		sentNow := false
		if !time.Now().Before(nextSend) {
			if !accepted && sendAttempts >= s.opts.retries {
				s.logger.Infof("Unable to send transaction %s after %d attempts; waiting for its blockhash to expire",
					s.sig, sendAttempts)

				return s.awaitExpiry(ctx)
			}
			nextSend = time.Now().Add(s.opts.resendInterval)
			sentNow = true
			if !accepted {
				sendAttempts++
			}

			switch s.send(ctx, accepted) {
			case sendAccepted:
				accepted = true
			case sendInvalid:
				return solana.Signature{}, s.sendError(sendAttempts)
			case sendPreflightFailed:
				preflightFailures++
				if preflightFailures >= s.opts.preflightRetries && !s.landed(ctx, false) {
					return solana.Signature{}, s.sendError(sendAttempts)
				}
			case sendRetry:
			}
		}

		if s.landed(ctx, true) {
			return s.sig, nil
		}

		if sentNow {
			expired, err := s.blockhashExpired(ctx, rpc.CommitmentConfirmed)
			if err != nil {
				s.logger.Infof("GetBlockHeight error: %v", err)
			}
			if expired {
				return s.awaitExpiry(ctx)
			}
		}

		time.Sleep(s.opts.delay)
	}
}

// send sends the signed transaction once. After a send was accepted, it skips the preflight
// simulation and only logs errors, since the transaction is already on its way.
func (s *signedTxSender) send(ctx context.Context, accepted bool) sendOutcome {
	txOpts := rpc.TransactionOpts{
		SkipPreflight: s.opts.skipPreflight || accepted,
		// Simulate at the commitment the blockhash was fetched at, on a node that has reached the
		// slot of that blockhash, so that a lagging node does not report BlockhashNotFound.
		PreflightCommitment: rpc.CommitmentConfirmed,
		MinContextSlot:      &s.minContextSlot,
	}
	_, err := s.client.SendTransactionWithOpts(ctx, s.tx, txOpts)
	if err == nil {
		return sendAccepted
	}

	err = newReadableRPCError(err)
	s.logger.Infof("Error sending transaction %s: %v", s.sig, err)
	if accepted {
		return sendAccepted
	}
	if s.firstErr == nil {
		s.firstErr = err
	}
	s.lastErr = err

	var sendErr *rpcSendError
	if !errors.As(err, &sendErr) {
		return sendRetry
	}

	switch {
	case sendErr.isAlreadyProcessed():
		s.logger.Infof("Transaction %s was already processed by an earlier send", s.sig)
		return sendAccepted
	case sendErr.isInvalidParams():
		return sendInvalid
	case sendErr.isBlockhashNotFound():
		return sendRetry
	case sendErr.isPreflightFailure():
		return sendPreflightFailed
	default:
		return sendRetry
	}
}

// landed reports whether the transaction has a status. If atCommitment is true, the status must
// have reached s.commitment.
func (s *signedTxSender) landed(ctx context.Context, atCommitment bool) bool {
	res, err := s.client.GetSignatureStatuses(ctx, false, s.sig)
	if err != nil {
		s.logger.Infof("GetSignatureStatuses error: %v", err)
		return false
	}
	if res == nil || len(res.Value) == 0 || res.Value[0] == nil {
		return false
	}

	return !atCommitment || reachedCommitment(res.Value[0].ConfirmationStatus, s.commitment)
}

func (s *signedTxSender) blockhashExpired(ctx context.Context, commitment rpc.CommitmentType) (bool, error) {
	height, err := s.client.GetBlockHeight(ctx, commitment)
	if err != nil {
		return false, err
	}

	return height > s.lastValidBlockHeight, nil
}

// awaitExpiry waits until a finalized block is past the last valid block height of the
// transaction, then looks the signature up once more. After that point no block can include the
// transaction, and any block that did include it is finalized, so the lookup is final.
func (s *signedTxSender) awaitExpiry(ctx context.Context) (solana.Signature, error) {
	for rpcErrors := 0; ; {
		expired, err := s.blockhashExpired(ctx, rpc.CommitmentFinalized)
		if expired {
			break
		}
		if err != nil {
			rpcErrors++
			if rpcErrors > s.opts.retries {
				return solana.Signature{}, fmt.Errorf("unable to check whether transaction %s expired: %w%s",
					s.sig, err, s.sendErrorSuffix())
			}
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return solana.Signature{}, fmt.Errorf("transaction %s may still land until block height %d: %w",
				s.sig, s.lastValidBlockHeight, ctxErr)
		}
		time.Sleep(max(s.opts.resendInterval, s.opts.delay))
	}

	res, err := s.client.GetSignatureStatuses(ctx, true, s.sig)
	if err != nil {
		return solana.Signature{}, fmt.Errorf("transaction %s expired, but unable to check whether it landed: %w%s",
			s.sig, err, s.sendErrorSuffix())
	}
	if res != nil && len(res.Value) > 0 && res.Value[0] != nil {
		s.logger.Infof("Transaction %s landed before its blockhash expired", s.sig)
		return s.sig, nil
	}

	return solana.Signature{}, fmt.Errorf("%w: signature %s, last valid block height %d%s",
		ErrTransactionExpired, s.sig, s.lastValidBlockHeight, s.sendErrorSuffix())
}

// sendError returns the send errors. It keeps the first error, because a later error such as
// BlockhashNotFound can hide the real cause.
func (s *signedTxSender) sendError(attempts int) error {
	if attempts == 1 {
		return s.lastErr
	}
	if s.firstErr.Error() == s.lastErr.Error() {
		return fmt.Errorf("send transaction failed after %d attempts: %w", attempts, s.lastErr)
	}

	return fmt.Errorf("send transaction failed after %d attempts: first error: %w; last error: %w",
		attempts, s.firstErr, s.lastErr)
}

func (s *signedTxSender) sendErrorSuffix() string {
	switch {
	case s.firstErr == nil:
		return ""
	case s.firstErr.Error() == s.lastErr.Error():
		return fmt.Sprintf(" (send error: %v)", s.lastErr)
	default:
		return fmt.Sprintf(" (first send error: %v; last send error: %v)", s.firstErr, s.lastErr)
	}
}

func reachedCommitment(status rpc.ConfirmationStatusType, commitment rpc.CommitmentType) bool {
	switch commitment { //nolint:exhaustive // other commitment levels are deprecated
	case rpc.CommitmentFinalized:
		return status == rpc.ConfirmationStatusFinalized
	case rpc.CommitmentProcessed:
		return status != ""
	default:
		return status == rpc.ConfirmationStatusConfirmed || status == rpc.ConfirmationStatusFinalized
	}
}

// Error codes and TransactionError names that a Solana RPC node returns from sendTransaction.
// solana-go does not define them. See the Agave sources:
// rpc-client-api/src/custom_error.rs, rpc/src/rpc.rs (send_transaction) and
// the TransactionError enum in the solana-transaction-error crate.
const (
	// rpcCodeInvalidParams is the standard JSON-RPC 2.0 "invalid params" code. sendTransaction
	// returns it when the transaction cannot be decoded, sanitized or resolved.
	rpcCodeInvalidParams = -32602
	// rpcCodePreflightFailure is JSON_RPC_SERVER_ERROR_SEND_TRANSACTION_PREFLIGHT_FAILURE. The node
	// simulated the transaction and the simulation failed. Data holds the simulation result.
	rpcCodePreflightFailure = -32002

	txErrBlockhashNotFound = "BlockhashNotFound"
	txErrAlreadyProcessed  = "AlreadyProcessed"

	maxSimulationLogLines = 5
)

// rpcSendError is a readable form of a *jsonrpc.RPCError. The Error method of jsonrpc.RPCError
// returns a debug dump of the struct. rpcSendError shows only the RPC message, the simulation
// error and the last lines of the simulation logs.
type rpcSendError struct {
	rpcErr *jsonrpc.RPCError
	txErr  any
	logs   []string
}

// newReadableRPCError wraps err in an rpcSendError if err is a *jsonrpc.RPCError.
// Other errors are returned unchanged.
func newReadableRPCError(err error) error {
	var rpcErr *jsonrpc.RPCError
	if !errors.As(err, &rpcErr) {
		return err
	}

	sendErr := &rpcSendError{rpcErr: rpcErr}
	data, ok := rpcErr.Data.(map[string]any)
	if !ok {
		return sendErr
	}
	sendErr.txErr = data["err"]

	rawLogs, _ := data["logs"].([]any)
	for i := len(rawLogs) - 1; i >= 0 && len(sendErr.logs) < maxSimulationLogLines; i-- {
		if line, isString := rawLogs[i].(string); isString && strings.TrimSpace(line) != "" {
			sendErr.logs = append(sendErr.logs, line)
		}
	}
	slices.Reverse(sendErr.logs)

	return sendErr
}

func (e *rpcSendError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "rpc error %d: %s", e.rpcErr.Code, e.rpcErr.Message)
	if e.txErr != nil {
		b.WriteString("; err: ")
		b.WriteString(formatTxErr(e.txErr))
	}
	if len(e.logs) > 0 {
		b.WriteString("; logs: ")
		b.WriteString(strings.Join(e.logs, "; "))
	}

	return b.String()
}

func (e *rpcSendError) Unwrap() error {
	return e.rpcErr
}

func (e *rpcSendError) isPreflightFailure() bool {
	return e.rpcErr.Code == rpcCodePreflightFailure
}

func (e *rpcSendError) isInvalidParams() bool {
	return e.rpcErr.Code == rpcCodeInvalidParams
}

func (e *rpcSendError) isBlockhashNotFound() bool {
	return e.hasTxErr(txErrBlockhashNotFound, "blockhash not found")
}

func (e *rpcSendError) isAlreadyProcessed() bool {
	return e.hasTxErr(txErrAlreadyProcessed, "already been processed")
}

// hasTxErr reports whether this is a preflight failure with the TransactionError name. If the RPC
// response has no err data, it looks for messageText in the RPC message.
func (e *rpcSendError) hasTxErr(name, messageText string) bool {
	if !e.isPreflightFailure() {
		return false
	}
	if e.txErr != nil {
		s, ok := e.txErr.(string)
		return ok && s == name
	}

	return strings.Contains(strings.ToLower(e.rpcErr.Message), messageText)
}

// formatTxErr formats a TransactionError from the RPC response, for example
// "BlockhashNotFound" or {"InstructionError":[0,{"Custom":1}]}.
func formatTxErr(txErr any) string {
	if s, ok := txErr.(string); ok {
		return s
	}
	encoded, err := json.Marshal(txErr)
	if err != nil {
		return fmt.Sprintf("%v", txErr)
	}

	return string(encoded)
}

func getenv[T any](key string, defaultValue T, converter func(string) (T, error)) T {
	value, found := os.LookupEnv(key)
	if !found || value == "" {
		return defaultValue
	}

	convertedValue, err := converter(value)
	if err != nil {
		return defaultValue
	}

	return convertedValue
}
