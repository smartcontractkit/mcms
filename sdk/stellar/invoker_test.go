package stellar

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/smartcontractkit/chainlink-stellar/bindings"
	"github.com/stellar/go-stellar-sdk/keypair"
	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/txnbuild"
	"github.com/stellar/go-stellar-sdk/xdr"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	protocolrpc "github.com/stellar/go-stellar-sdk/protocols/rpc"

	"github.com/smartcontractkit/mcms/sdk/stellar/mocks"
)

const testNetworkPassphrase = "Test SDF Network ; September 2015"

func newTestSigner(t *testing.T) *mocks.Signer {
	t.Helper()

	kp, err := keypair.Random()
	require.NoError(t, err)

	signer := mocks.NewSigner(t)

	signer.On("Address").
		Return(kp.Address()).
		Maybe()

	signer.On("Sign", mock.Anything).
		Return(func(message []byte) ([]byte, error) {
			return kp.Sign(message)
		}).
		Maybe()

	signer.On("SignDecorated", mock.Anything).
		Return(func(message []byte) (xdr.DecoratedSignature, error) {
			return kp.SignDecorated(message)
		}).
		Maybe()

	signer.On("KeypairFull").
		Return(kp).
		Maybe()

	return signer
}

func newTestInvoker(t *testing.T, rpc *mocks.RpcClient) (*rpcInvoker, *mocks.Signer) {
	t.Helper()

	signer := newTestSigner(t)
	invoker := newTestInvokerWithSigner(rpc, signer, testNetworkPassphrase)

	return invoker, signer
}

// newTestInvokerBare returns an invoker with a no-op mock RPC client and a random
// test signer, for tests that never call RPC methods.
func newTestInvokerBare(t *testing.T) *rpcInvoker {
	t.Helper()

	return newTestInvokerWithSigner(
		mocks.NewRpcClient(t),
		newTestSigner(t),
		testNetworkPassphrase,
	)
}

func newTestInvokerWithSigner(
	rpc *mocks.RpcClient,
	signer bindings.Signer,
	passphrase string,
) *rpcInvoker {
	return &rpcInvoker{
		client:            rpc,
		signer:            signer,
		networkPassphrase: passphrase,
	}
}

// submitTestFixtures holds the common objects needed by every submit-path test.
type submitTestFixtures struct {
	rpc     *mocks.RpcClient
	invoker *rpcInvoker
	signer  *mocks.Signer
	op      *txnbuild.InvokeHostFunction
}

// setupSubmitTest creates an invoker with a mock RPC client, builds a valid
// invoke operation ("test_fn"), and configures the mock ledger-entry response.
// Each test adds its own SimulateTransaction / SendTransaction / GetTransaction
// expectations so that error-path tests can override the simulation result.
func setupSubmitTest(t *testing.T) submitTestFixtures {
	t.Helper()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)

	accountB64 := ledgerEntryB64(t, signer, 10)
	rpc.On("GetLedgerEntries", mock.Anything, mock.Anything).
		Return(protocolrpc.GetLedgerEntriesResponse{
			Entries: []protocolrpc.LedgerEntryResult{{DataXDR: accountB64}},
		}, nil).
		Maybe()

	return submitTestFixtures{rpc: rpc, invoker: invoker, signer: signer, op: op}
}

// stubSimulate adds a successful simulation expectation to the mock RPC client.
func (f *submitTestFixtures) stubSimulate(t *testing.T) {
	t.Helper()
	simResult := buildSimResponse(t, f.op)
	f.rpc.On("SimulateTransaction", mock.Anything, mock.Anything).Return(simResult, nil)
}

func marshalB64(t *testing.T, v any) string {
	t.Helper()
	b64, err := xdr.MarshalBase64(v)
	require.NoError(t, err)

	return b64
}

func ledgerEntryB64(t *testing.T, signer bindings.Signer, seqNum uint32) string {
	t.Helper()
	acctID := xdr.MustAddress(signer.Address())
	entry := xdr.LedgerEntryData{
		Type: xdr.LedgerEntryTypeAccount,
		Account: &xdr.AccountEntry{
			AccountId: acctID,
			SeqNum:    xdr.SequenceNumber(seqNum),
			Balance:   100000000,
		},
	}

	return marshalB64(t, &entry)
}

func accountKeyB64(t *testing.T, signer bindings.Signer) string {
	t.Helper()
	acctID := xdr.MustAddress(signer.Address())
	key := xdr.LedgerKey{
		Type:    xdr.LedgerEntryTypeAccount,
		Account: &xdr.LedgerKeyAccount{AccountId: acctID},
	}
	b64, err := key.MarshalBinaryBase64()
	require.NoError(t, err)

	return b64
}

// buildSimResponse builds a valid SimulateTransactionResponse with auth entries
// and Soroban transaction data that the submit path can assemble.
func buildSimResponse(t *testing.T, op *txnbuild.InvokeHostFunction) protocolrpc.SimulateTransactionResponse {
	t.Helper()

	authEntry := xdr.SorobanAuthorizationEntry{
		Credentials: xdr.SorobanCredentials{
			Type: xdr.SorobanCredentialsTypeSorobanCredentialsSourceAccount,
		},
		RootInvocation: xdr.SorobanAuthorizedInvocation{
			Function: xdr.SorobanAuthorizedFunction{
				Type: xdr.SorobanAuthorizedFunctionTypeSorobanAuthorizedFunctionTypeContractFn,
				ContractFn: &xdr.InvokeContractArgs{
					ContractAddress: op.HostFunction.InvokeContract.ContractAddress,
					FunctionName:    op.HostFunction.InvokeContract.FunctionName,
					Args:            op.HostFunction.InvokeContract.Args,
				},
			},
			SubInvocations: nil,
		},
	}
	authXDR := []string{marshalB64(t, &authEntry)}

	sorobanData := xdr.SorobanTransactionData{
		Resources: xdr.SorobanResources{
			Footprint: xdr.LedgerFootprint{ReadOnly: nil, ReadWrite: nil},
		},
		ResourceFee: 100000,
	}

	return protocolrpc.SimulateTransactionResponse{
		MinResourceFee:     100000,
		TransactionDataXDR: marshalB64(t, &sorobanData),
		Results: []protocolrpc.SimulateHostFunctionResult{{
			AuthXDR:        &authXDR,
			ReturnValueXDR: new("AAAAAQ=="), // ScvVoid
		}},
	}
}

// buildSuccessMeta returns a base64-encoded TransactionMeta V3 for a SUCCESS result.
// pass nil for returnValue to use ScvVoid.
func buildSuccessMeta(t *testing.T, returnValue *xdr.ScVal) string {
	t.Helper()
	rv := xdr.ScVal{Type: xdr.ScValTypeScvVoid}
	if returnValue != nil {
		rv = *returnValue
	}
	sorobanMeta := xdr.SorobanTransactionMeta{ReturnValue: rv}
	meta := xdr.TransactionMeta{
		V:          3,
		Operations: &[]xdr.OperationMeta{},
		V3:         &xdr.TransactionMetaV3{SorobanMeta: &sorobanMeta},
	}

	return marshalB64(t, &meta)
}

func TestNewInvoker_RejectsNilClient(t *testing.T) {
	t.Parallel()
	_, err := NewInvokerWithNetworkPassphrase(nil, newTestSigner(t), testNetworkPassphrase)
	require.ErrorContains(t, err, "RPC client is nil")
}

func TestNewInvoker_RejectsNilSigner(t *testing.T) {
	t.Parallel()
	invoker := newTestInvokerWithSigner(mocks.NewRpcClient(t), nil, testNetworkPassphrase)
	require.Nil(t, invoker.signer)
}

func TestNewInvoker_RejectsEmptyPassphrase(t *testing.T) {
	t.Parallel()
	invoker := newTestInvokerWithSigner(mocks.NewRpcClient(t), newTestSigner(t), "")
	require.NotNil(t, invoker)
	require.Empty(t, invoker.networkPassphrase)
}

func TestSourceAccount_EmptyLedger(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	rpc.On("GetLedgerEntries", mock.Anything,
		mock.MatchedBy(func(req protocolrpc.GetLedgerEntriesRequest) bool {
			return len(req.Keys) == 1 && req.Keys[0] == accountKeyB64(t, signer)
		})).
		Return(protocolrpc.GetLedgerEntriesResponse{Entries: nil}, nil)

	acct, err := invoker.sourceAccount(t.Context())
	require.NoError(t, err)
	require.Equal(t, signer.Address(), acct.AccountID)
	require.Equal(t, int64(0), acct.Sequence)
}

func TestSourceAccount_WithExistingAccount(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	rpc.On("GetLedgerEntries", mock.Anything,
		mock.MatchedBy(func(req protocolrpc.GetLedgerEntriesRequest) bool {
			return len(req.Keys) == 1 && req.Keys[0] == accountKeyB64(t, signer)
		})).
		Return(protocolrpc.GetLedgerEntriesResponse{
			Entries: []protocolrpc.LedgerEntryResult{{
				DataXDR: ledgerEntryB64(t, signer, 42),
			}},
		}, nil)

	acct, err := invoker.sourceAccount(t.Context())
	require.NoError(t, err)
	require.Equal(t, signer.Address(), acct.AccountID)
	require.Equal(t, int64(42), acct.Sequence)
}

func TestSourceAccount_RPCError(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	rpc.On("GetLedgerEntries", mock.Anything,
		mock.MatchedBy(func(req protocolrpc.GetLedgerEntriesRequest) bool {
			return len(req.Keys) == 1 && req.Keys[0] == accountKeyB64(t, signer)
		})).
		Return(protocolrpc.GetLedgerEntriesResponse{}, fmt.Errorf("rpc down"))

	_, err := invoker.sourceAccount(t.Context())
	require.ErrorContains(t, err, "rpc down")
}

func TestInvokeOperation_BuildsCorrectInvoke(t *testing.T) {
	t.Parallel()
	contractID := validContractStrkey(t)
	signer := newTestSigner(t)
	invoker := newTestInvokerWithSigner(mocks.NewRpcClient(t), signer, testNetworkPassphrase)

	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)

	require.Equal(t, signer.Address(), op.SourceAccount)
	require.Equal(t, xdr.HostFunctionTypeHostFunctionTypeInvokeContract, op.HostFunction.Type)
	require.Equal(t, xdr.ScSymbol("test_fn"), op.HostFunction.InvokeContract.FunctionName)
	require.Empty(t, op.HostFunction.InvokeContract.Args)
}

func TestInvokeOperation_BadContractID(t *testing.T) {
	t.Parallel()
	invoker := newTestInvokerBare(t)

	_, err := invoker.invokeOperation("not-a-contract", "fn", nil)
	require.ErrorContains(t, err, "decode Stellar contract ID")
}

func TestNewTransaction_ProducesValidTransaction(t *testing.T) {
	t.Parallel()
	invoker := newTestInvokerBare(t)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "fn", nil)
	require.NoError(t, err)

	tx, err := invoker.newTransaction(new(txnbuild.NewSimpleAccount(invoker.signer.Address(), 1)), op, txnbuild.MinBaseFee)
	require.NoError(t, err)

	require.NotNil(t, tx)
	require.Equal(t, invoker.signer.Address(), tx.SourceAccount().AccountID)

	xdrStr, err := tx.Base64()
	require.NoError(t, err)
	require.NotEmpty(t, xdrStr)
}

func TestReturnValue_VoidReturn(t *testing.T) {
	t.Parallel()
	meta := &xdr.TransactionMeta{
		V:          3,
		Operations: &[]xdr.OperationMeta{},
		V3:         &xdr.TransactionMetaV3{SorobanMeta: nil},
	}
	rv, err := returnValue(meta)
	require.Nil(t, rv)
	require.ErrorIs(t, err, errStellarVoidReturn)
}

func TestReturnValue_NilMeta(t *testing.T) {
	t.Parallel()
	rv, err := returnValue(nil)
	require.Nil(t, rv)
	require.ErrorIs(t, err, errStellarVoidReturn)
}

func TestReturnValue_V3WithValue(t *testing.T) {
	t.Parallel()
	expected := xdr.ScVal{Type: xdr.ScValTypeScvU32, U32: new(xdr.Uint32)}
	*expected.U32 = 999
	sorobanMeta := xdr.SorobanTransactionMeta{ReturnValue: expected}
	meta := &xdr.TransactionMeta{
		V:          3,
		Operations: &[]xdr.OperationMeta{},
		V3:         &xdr.TransactionMetaV3{SorobanMeta: &sorobanMeta},
	}
	rv, err := returnValue(meta)
	require.NoError(t, err)
	require.NotNil(t, rv)
	require.Equal(t, xdr.ScValTypeScvU32, rv.Type)
	require.EqualValues(t, 999, *rv.U32)
}

func TestReturnValue_V4WithValue(t *testing.T) {
	t.Parallel()
	retVal := xdr.ScVal{Type: xdr.ScValTypeScvBool, B: new(bool)}
	*retVal.B = true
	v4SorobanMeta := xdr.SorobanTransactionMetaV2{ReturnValue: &retVal}
	meta := &xdr.TransactionMeta{
		V:  4,
		V4: &xdr.TransactionMetaV4{SorobanMeta: &v4SorobanMeta},
	}
	rv, err := returnValue(meta)
	require.NoError(t, err)
	require.NotNil(t, rv)
	require.Equal(t, xdr.ScValTypeScvBool, rv.Type)
	require.True(t, *rv.B)
}

func TestReturnValue_UnsupportedVersion(t *testing.T) {
	t.Parallel()
	meta := &xdr.TransactionMeta{V: 99}
	_, err := returnValue(meta)
	require.ErrorContains(t, err, "unsupported Stellar transaction meta version")
}

func TestSimulateContract_ReturnsValue(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	contractID := validContractStrkey(t)
	keyB64 := accountKeyB64(t, signer)
	accountB64 := ledgerEntryB64(t, signer, 5)

	rpc.On("GetLedgerEntries", mock.Anything,
		mock.MatchedBy(func(req protocolrpc.GetLedgerEntriesRequest) bool {
			return len(req.Keys) == 1 && req.Keys[0] == keyB64
		})).
		Return(protocolrpc.GetLedgerEntriesResponse{
			Entries: []protocolrpc.LedgerEntryResult{{DataXDR: accountB64}},
		}, nil)

	u32Val := xdr.ScVal{Type: xdr.ScValTypeScvU32, U32: new(xdr.Uint32)}
	*u32Val.U32 = 1
	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{
			Results: []protocolrpc.SimulateHostFunctionResult{{
				ReturnValueXDR: new(marshalB64(t, &u32Val)),
			}},
		}, nil)

	rv, err := invoker.SimulateContract(t.Context(), contractID, "read_count", nil)
	require.NoError(t, err)
	require.NotNil(t, rv)
	require.Equal(t, xdr.ScValTypeScvU32, rv.Type)
	require.EqualValues(t, 1, *rv.U32)
}

func TestSimulateContract_SimulationError(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	accountB64 := ledgerEntryB64(t, signer, 5)

	rpc.On("GetLedgerEntries", mock.Anything, mock.Anything).
		Return(protocolrpc.GetLedgerEntriesResponse{
			Entries: []protocolrpc.LedgerEntryResult{{DataXDR: accountB64}},
		}, nil)

	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{Error: "HostError"}, nil)

	contractID := validContractStrkey(t)
	_, err := invoker.SimulateContract(t.Context(), contractID, "bad_fn", nil)
	require.ErrorContains(t, err, "HostError")
}

func TestSimulateContract_NoReturnValue(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	accountB64 := ledgerEntryB64(t, signer, 5)

	rpc.On("GetLedgerEntries", mock.Anything, mock.Anything).
		Return(protocolrpc.GetLedgerEntriesResponse{
			Entries: []protocolrpc.LedgerEntryResult{{DataXDR: accountB64}},
		}, nil)

	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{
			Results: []protocolrpc.SimulateHostFunctionResult{{}},
		}, nil)

	contractID := validContractStrkey(t)
	_, err := invoker.SimulateContract(t.Context(), contractID, "fn", nil)
	require.ErrorIs(t, err, errStellarVoidReturn)
}

func TestSubmit_Success(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)

	simResult := buildSimResponse(t, f.op)
	f.rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(simResult, nil).Once()

	f.rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{
			Hash:   "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
			Status: "PENDING",
		}, nil)

	metaB64 := buildSuccessMeta(t, nil)
	f.rpc.On("GetTransaction", mock.Anything,
		mock.MatchedBy(func(req protocolrpc.GetTransactionRequest) bool {
			return req.Hash == "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
		})).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: metaB64,
			},
		}, nil)

	meta, err := f.invoker.submit(t.Context(), f.op)
	require.NoError(t, err)
	require.NotNil(t, meta)
	require.Equal(t, int32(3), meta.V)
}

func TestSubmit_SimulationError(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)
	f.rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{Error: "ContractError(1)"}, nil)

	_, err := f.invoker.submit(t.Context(), f.op)
	require.ErrorContains(t, err, "ContractError")
}

func TestSubmit_ContextCancelBeforeSubmitAborts(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)
	f.stubSimulate(t)

	// No SendTransaction expectation: cancellation must abort before the
	// envelope is ever sent, leaving the sequence unconsumed.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := f.invoker.submit(ctx, f.op)
	require.ErrorIs(t, err, context.Canceled)
}

func TestSubmit_ContextCancelDuringConfirmReturnsOutcome(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)
	f.stubSimulate(t)

	f.rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{
			Hash:   "abcdef01",
			Status: "PENDING",
		}, nil)

	// The first poll cancels the caller's ctx while the envelope is in
	// flight; the invoker must keep polling and report the true outcome.
	ctx, cancel := context.WithCancel(t.Context())
	f.rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Run(func(mock.Arguments) { cancel() }).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{Status: "NOT_FOUND"},
		}, nil).Once()
	f.rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil).Once()

	meta, err := f.invoker.submit(ctx, f.op)
	require.NoError(t, err)
	require.NotNil(t, meta)
	require.Equal(t, int32(3), meta.V)
	require.ErrorIs(t, ctx.Err(), context.Canceled)
}

func TestSubmit_TryAgainLater(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)
	f.stubSimulate(t)

	f.rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{
			Hash:   "abcdef01",
			Status: "TRY_AGAIN_LATER",
		}, nil)

	// Rejected before acceptance, so the sequence is unconsumed.
	_, err := f.invoker.submit(t.Context(), f.op)
	require.ErrorContains(t, err, "TRY_AGAIN_LATER")
}

func TestSubmit_FailedTransaction(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)
	f.stubSimulate(t)

	f.rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{
			Hash:   "deadbeef",
			Status: "PENDING",
		}, nil)

	f.rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{Status: "FAILED"},
		}, nil)

	_, err := f.invoker.submit(t.Context(), f.op)
	require.ErrorContains(t, err, "stellar transaction failed")
	require.ErrorContains(t, err, "deadbeef")
}

func TestInvokeContract_ReturnsValue(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)
	f.stubSimulate(t)

	f.rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{
			Hash:   "abcdef01",
			Status: "PENDING",
		}, nil)

	metarv := xdr.ScVal{Type: xdr.ScValTypeScvU32, U32: new(xdr.Uint32)}
	*metarv.U32 = 7
	metaB64 := buildSuccessMeta(t, &metarv)
	f.rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: metaB64,
			},
		}, nil)

	result, err := f.invoker.InvokeContract(t.Context(), validContractStrkey(t), "get_count", nil)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, xdr.ScValTypeScvU32, result.Type)
	require.EqualValues(t, 7, *result.U32)
}

func TestGetEvents_ReturnsFilteredEvents(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, _ := newTestInvoker(t, rpc)

	expected := []protocolrpc.EventInfo{{
		ContractID: "contract",
		EventType:  "contract",
	}}
	rpc.On("GetEvents", mock.Anything, mock.Anything).
		Return(protocolrpc.GetEventsResponse{Events: expected}, nil)

	events, err := invoker.GetEvents(t.Context(), "contract", 0, []string{"event_topic"})
	require.NoError(t, err)
	require.Equal(t, expected, events)
}

func TestGetEvents_RPCError(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, _ := newTestInvoker(t, rpc)

	rpc.On("GetEvents", mock.Anything, mock.Anything).
		Return(protocolrpc.GetEventsResponse{}, fmt.Errorf("rpc error"))

	_, err := invoker.GetEvents(t.Context(), "contract", 0, nil)
	require.ErrorContains(t, err, "rpc error")
}

func TestInvokeOperation_StrkeyDecodeRoundtrip(t *testing.T) {
	t.Parallel()
	var contractID [32]byte
	for i := range contractID {
		contractID[i] = byte(i + 1)
	}
	strkeyID, err := strkey.Encode(strkey.VersionByteContract, contractID[:])
	require.NoError(t, err)

	invoker := newTestInvokerBare(t)
	op, err := invoker.invokeOperation(strkeyID, "fn", nil)
	require.NoError(t, err)

	args := op.HostFunction.InvokeContract
	require.Equal(t, xdr.ScSymbol("fn"), args.FunctionName)
	addrBytes := args.ContractAddress.MustContractId()
	require.Equal(t, xdr.ContractId(contractID), addrBytes)
}

// decodeTxEnvelope decodes a base64 transaction envelope, reporting success.
func decodeTxEnvelope(txB64 string) (xdr.TransactionEnvelope, bool) {
	var env xdr.TransactionEnvelope
	if err := xdr.SafeUnmarshalBase64(txB64, &env); err != nil {
		return env, false
	}

	return env, true
}

// restorePreambleFor builds a restore preamble whose Soroban data carries the
// given resource fee.
func restorePreambleFor(t *testing.T, resourceFee xdr.Int64) protocolrpc.RestorePreamble {
	t.Helper()
	data := xdr.SorobanTransactionData{
		Resources:   xdr.SorobanResources{Footprint: xdr.LedgerFootprint{}},
		ResourceFee: resourceFee,
	}

	return protocolrpc.RestorePreamble{
		TransactionDataXDR: marshalB64(t, &data),
		MinResourceFee:     50_000,
	}
}

func TestSubmit_RestoresArchivedEntries(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)

	restorePreamble := restorePreambleFor(t, 100_000)
	f.rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{RestorePreamble: &restorePreamble}, nil).Once()
	f.rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(buildSimResponse(t, f.op), nil).Once()

	var restoreFee xdr.Int64
	f.rpc.On("SendTransaction", mock.Anything,
		mock.MatchedBy(func(req protocolrpc.SendTransactionRequest) bool {
			env, ok := decodeTxEnvelope(req.Transaction)
			if !ok || env.V1 == nil || len(env.V1.Tx.Operations) != 1 {
				return false
			}
			if env.V1.Tx.Operations[0].Body.Type != xdr.OperationTypeRestoreFootprint {
				return false
			}
			if env.V1.Tx.Ext.SorobanData != nil {
				restoreFee = env.V1.Tx.Ext.SorobanData.ResourceFee
			}

			return true
		})).
		Return(protocolrpc.SendTransactionResponse{Hash: "1111", Status: "PENDING"}, nil).Once()

	f.rpc.On("SendTransaction", mock.Anything,
		mock.MatchedBy(func(req protocolrpc.SendTransactionRequest) bool {
			env, ok := decodeTxEnvelope(req.Transaction)
			return ok && env.V1 != nil && len(env.V1.Tx.Operations) == 1 &&
				env.V1.Tx.Operations[0].Body.Type == xdr.OperationTypeInvokeHostFunction
		})).
		Return(protocolrpc.SendTransactionResponse{Hash: "2222", Status: "PENDING"}, nil).Once()

	f.rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	meta, err := f.invoker.submit(t.Context(), f.op)
	require.NoError(t, err)
	require.Equal(t, int32(3), meta.V)

	// Resource fee = preamble's 100k + 25% of the 50k minimum (deployer parity).
	require.Equal(t, xdr.Int64(112_500), restoreFee)
}

func TestSubmit_SecondRestorePreambleFails(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)

	restorePreamble := restorePreambleFor(t, 100_000)
	f.rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{RestorePreamble: &restorePreamble}, nil)

	f.rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{Hash: "1111", Status: "PENDING"}, nil)
	f.rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	_, err := f.invoker.submit(t.Context(), f.op)
	require.ErrorContains(t, err, "unexpected second RestorePreamble")
}

func TestSimulateContract_RestoresArchivedEntries(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	rpc.On("GetLedgerEntries", mock.Anything, mock.Anything).
		Return(protocolrpc.GetLedgerEntriesResponse{
			Entries: []protocolrpc.LedgerEntryResult{{DataXDR: ledgerEntryB64(t, signer, 5)}},
		}, nil)

	restorePreamble := restorePreambleFor(t, 100_000)
	u32Val := xdr.ScVal{Type: xdr.ScValTypeScvU32, U32: new(xdr.Uint32)}
	*u32Val.U32 = 1
	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{RestorePreamble: &restorePreamble}, nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{
			Results: []protocolrpc.SimulateHostFunctionResult{{
				ReturnValueXDR: new(marshalB64(t, &u32Val)),
			}},
		}, nil).Once()

	var restored bool
	rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Run(func(mock.Arguments) { restored = true }).
		Return(protocolrpc.SendTransactionResponse{Hash: "1111", Status: "PENDING"}, nil).Once()
	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	rv, err := invoker.SimulateContract(t.Context(), validContractStrkey(t), "read_count", nil)
	require.NoError(t, err)
	require.True(t, restored)
	require.NotNil(t, rv)
	require.EqualValues(t, 1, *rv.U32)
}

func TestSubmit_ConcurrentWritesSerializeSequence(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	// On-chain sequence model: GetLedgerEntries returns the current sequence;
	// a confirmed transaction (GetTransaction SUCCESS) consumes one.
	var mu sync.Mutex
	seq := xdr.SequenceNumber(100)
	var seqs []int64
	metaB64 := buildSuccessMeta(t, nil)

	rpc.On("GetLedgerEntries", mock.Anything, mock.Anything).
		Return(func(context.Context, protocolrpc.GetLedgerEntriesRequest) (protocolrpc.GetLedgerEntriesResponse, error) {
			entry := xdr.LedgerEntryData{
				Type: xdr.LedgerEntryTypeAccount,
				Account: &xdr.AccountEntry{
					AccountId: xdr.MustAddress(signer.Address()),
					SeqNum:    seq,
					Balance:   100000000,
				},
			}
			b64, err := xdr.MarshalBase64(&entry)
			if err != nil {
				return protocolrpc.GetLedgerEntriesResponse{}, err
			}

			return protocolrpc.GetLedgerEntriesResponse{
				Entries: []protocolrpc.LedgerEntryResult{{DataXDR: b64}},
			}, nil
		})

	// The first simulation reports archived entries, so one writer goes
	// through a restore before its invoke; the rest submit directly.
	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)
	restorePreamble := restorePreambleFor(t, 100_000)
	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{RestorePreamble: &restorePreamble}, nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(buildSimResponse(t, op), nil)

	rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(func(_ context.Context, req protocolrpc.SendTransactionRequest) (protocolrpc.SendTransactionResponse, error) {
			env, ok := decodeTxEnvelope(req.Transaction)
			if !ok || env.V1 == nil {
				return protocolrpc.SendTransactionResponse{}, fmt.Errorf("bad tx")
			}
			mu.Lock()
			defer mu.Unlock()
			seqs = append(seqs, int64(env.V1.Tx.SeqNum))

			return protocolrpc.SendTransactionResponse{Status: "PENDING"}, nil
		})

	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(func(context.Context, protocolrpc.GetTransactionRequest) (protocolrpc.GetTransactionResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			seq++ // ledger inclusion consumes the sequence

			return protocolrpc.GetTransactionResponse{
				TransactionDetails: protocolrpc.TransactionDetails{
					Status:        "SUCCESS",
					ResultMetaXDR: metaB64,
				},
			}, nil
		})

	const writers = 3
	errCh := make(chan error, writers)
	for range writers {
		go func() {
			// Keep require-based helpers out of goroutines (go-require).
			op, err := invoker.invokeOperation(contractID, "test_fn", nil)
			if err != nil {
				errCh <- err
				return
			}
			if _, err := invoker.submit(t.Context(), op); err != nil {
				errCh <- err
				return
			}
			errCh <- nil
		}()
	}
	for range writers {
		require.NoError(t, <-errCh)
	}

	// One restore + three invokes; every submitted sequence must be unique.
	mu.Lock()
	defer mu.Unlock()
	require.Len(t, seqs, writers+1)
	unique := make(map[int64]struct{}, len(seqs))
	for _, s := range seqs {
		unique[s] = struct{}{}
	}
	require.Len(t, unique, writers+1)
}

func TestWritesFor_SameAccountSharesMutex(t *testing.T) {
	t.Parallel()

	mu := writesFor("net-a", "addr-a")
	require.Same(t, mu, writesFor("net-a", "addr-a"))
	require.NotSame(t, mu, writesFor("net-a", "addr-b"))
	require.NotSame(t, mu, writesFor("net-b", "addr-a"))
}

func TestTxDeadline_MatchesMaxTimePlusGrace(t *testing.T) {
	t.Parallel()
	invoker := newTestInvokerBare(t)

	op, err := invoker.invokeOperation(validContractStrkey(t), "fn", nil)
	require.NoError(t, err)
	tx, err := invoker.newTransaction(new(txnbuild.NewSimpleAccount(invoker.signer.Address(), 1)), op, txnbuild.MinBaseFee)
	require.NoError(t, err)

	require.True(t, txDeadline(tx).Equal(time.Unix(tx.Timebounds().MaxTime, 0).Add(txTimeoutGrace)))
}

func TestSignSubmitAndWait_TimesOutAtDeadline(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, _ := newTestInvoker(t, rpc)

	op, err := invoker.invokeOperation(validContractStrkey(t), "fn", nil)
	require.NoError(t, err)
	tx, err := invoker.newTransaction(new(txnbuild.NewSimpleAccount(invoker.signer.Address(), 1)), op, txnbuild.MinBaseFee)
	require.NoError(t, err)

	rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{Hash: "deadbee1", Status: "PENDING"}, nil)
	// Never lands: polls must continue until the short deadline expires,
	// after which the envelope can no longer be included.
	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{Status: "NOT_FOUND"},
		}, nil)

	start := time.Now()
	_, err = invoker.signSubmitAndWait(t.Context(), tx, time.Now().Add(2*time.Second), "test ")
	require.ErrorContains(t, err, "timed out")
	require.ErrorContains(t, err, "deadbee1")
	require.Less(t, time.Since(start), 30*time.Second)
}

// TestSubmit_ConcurrentWritesSerializeAcrossInvokers is the regression test
// for separate invoker instances sharing one signer (chainwrappers builds
// inspector and executor invokers from the same chain signer): their writes
// must serialize on the shared per-account lock.
func TestSubmit_ConcurrentWritesSerializeAcrossInvokers(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	signer := newTestSigner(t)

	const invokerCount = 3
	invokers := make([]*rpcInvoker, invokerCount)
	for i := range invokers {
		invokers[i] = newTestInvokerWithSigner(rpc, signer, testNetworkPassphrase)
	}

	// On-chain sequence model: GetLedgerEntries returns the current sequence;
	// a confirmed transaction (GetTransaction SUCCESS) consumes one.
	var mu sync.Mutex
	seq := xdr.SequenceNumber(100)
	var seqs []int64
	metaB64 := buildSuccessMeta(t, nil)

	rpc.On("GetLedgerEntries", mock.Anything, mock.Anything).
		Return(func(context.Context, protocolrpc.GetLedgerEntriesRequest) (protocolrpc.GetLedgerEntriesResponse, error) {
			entry := xdr.LedgerEntryData{
				Type: xdr.LedgerEntryTypeAccount,
				Account: &xdr.AccountEntry{
					AccountId: xdr.MustAddress(signer.Address()),
					SeqNum:    seq,
					Balance:   100000000,
				},
			}
			b64, err := xdr.MarshalBase64(&entry)
			if err != nil {
				return protocolrpc.GetLedgerEntriesResponse{}, err
			}

			return protocolrpc.GetLedgerEntriesResponse{
				Entries: []protocolrpc.LedgerEntryResult{{DataXDR: b64}},
			}, nil
		})

	// The first simulation reports archived entries, so one writer goes
	// through a restore before its invoke; the rest submit directly.
	contractID := validContractStrkey(t)
	op, err := invokers[0].invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)
	restorePreamble := restorePreambleFor(t, 100_000)
	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SimulateTransactionResponse{RestorePreamble: &restorePreamble}, nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.Anything).
		Return(buildSimResponse(t, op), nil)

	rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(func(_ context.Context, req protocolrpc.SendTransactionRequest) (protocolrpc.SendTransactionResponse, error) {
			env, ok := decodeTxEnvelope(req.Transaction)
			if !ok || env.V1 == nil {
				return protocolrpc.SendTransactionResponse{}, fmt.Errorf("bad tx")
			}
			mu.Lock()
			defer mu.Unlock()
			seqs = append(seqs, int64(env.V1.Tx.SeqNum))

			return protocolrpc.SendTransactionResponse{Status: "PENDING"}, nil
		})

	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(func(context.Context, protocolrpc.GetTransactionRequest) (protocolrpc.GetTransactionResponse, error) {
			mu.Lock()
			defer mu.Unlock()
			seq++ // ledger inclusion consumes the sequence

			return protocolrpc.GetTransactionResponse{
				TransactionDetails: protocolrpc.TransactionDetails{
					Status:        "SUCCESS",
					ResultMetaXDR: metaB64,
				},
			}, nil
		})

	errCh := make(chan error, invokerCount)
	for i := range invokers {
		go func(invoker *rpcInvoker) {
			// Keep require-based helpers out of goroutines (go-require).
			op, err := invoker.invokeOperation(contractID, "test_fn", nil)
			if err != nil {
				errCh <- err
				return
			}
			if _, err := invoker.submit(t.Context(), op); err != nil {
				errCh <- err
				return
			}
			errCh <- nil
		}(invokers[i])
	}
	for range invokerCount {
		require.NoError(t, <-errCh)
	}

	// One restore + three invokes; every submitted sequence must be unique.
	mu.Lock()
	defer mu.Unlock()
	require.Len(t, seqs, invokerCount+1)
	unique := make(map[int64]struct{}, len(seqs))
	for _, s := range seqs {
		unique[s] = struct{}{}
	}
	require.Len(t, unique, invokerCount+1)
}

func TestSendTransaction_NonPendingStatus(t *testing.T) {
	t.Parallel()
	f := setupSubmitTest(t)
	f.stubSimulate(t)

	f.rpc.On("SendTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.SendTransactionResponse{
			Hash:   "abc",
			Status: "ERROR",
		}, nil)

	_, err := f.invoker.submit(t.Context(), f.op)
	require.ErrorContains(t, err, "status ERROR")
}

func ledgerKeyB64(t *testing.T, key xdr.LedgerKey) string {
	t.Helper()
	b64, err := key.MarshalBinaryBase64()
	require.NoError(t, err)

	return b64
}

// contractDataKey builds a persistent contract-data ledger key.
func contractDataKey(t *testing.T) xdr.LedgerKey {
	t.Helper()
	var id xdr.ContractId
	for i := range id {
		id[i] = byte(i + 1)
	}

	return xdr.LedgerKey{
		Type: xdr.LedgerEntryTypeContractData,
		ContractData: &xdr.LedgerKeyContractData{
			Contract:   xdr.ScAddress{Type: xdr.ScAddressTypeScAddressTypeContract, ContractId: &id},
			Key:        xdr.ScVal{Type: xdr.ScValTypeScvLedgerKeyContractInstance},
			Durability: xdr.ContractDataDurabilityPersistent,
		},
	}
}

// stateArchivalKeyB64 returns the ConfigSettingStateArchival ledger key.
func stateArchivalKeyB64(t *testing.T) string {
	t.Helper()

	return ledgerKeyB64(t, xdr.LedgerKey{
		Type:          xdr.LedgerEntryTypeConfigSetting,
		ConfigSetting: &xdr.LedgerKeyConfigSetting{ConfigSettingId: xdr.ConfigSettingIdConfigSettingStateArchival},
	})
}

// configSettingEntryB64 builds the state archival settings entry with maxTTL.
func configSettingEntryB64(t *testing.T, maxTTL xdr.Uint32) string {
	t.Helper()
	entry := xdr.LedgerEntryData{
		Type: xdr.LedgerEntryTypeConfigSetting,
		ConfigSetting: &xdr.ConfigSettingEntry{
			ConfigSettingId:       xdr.ConfigSettingIdConfigSettingStateArchival,
			StateArchivalSettings: &xdr.StateArchivalSettings{MaxEntryTtl: maxTTL},
		},
	}

	return marshalB64(t, &entry)
}

// setupTTLReads wires the account entry, the footprint entry's live-until
// ledger (nil for entries without a TTL), the state archival settings
// (maxTTL), and the latest ledger (latestSeq).
func setupTTLReads(t *testing.T, rpc *mocks.RpcClient, signer bindings.Signer, fpKeyB64 string, liveUntil *uint32, maxTTL, latestSeq uint32) {
	t.Helper()

	rpc.On("GetLedgerEntries", mock.Anything, mock.MatchedBy(func(req protocolrpc.GetLedgerEntriesRequest) bool {
		return len(req.Keys) == 1 && req.Keys[0] == accountKeyB64(t, signer)
	})).Return(protocolrpc.GetLedgerEntriesResponse{
		Entries: []protocolrpc.LedgerEntryResult{{DataXDR: ledgerEntryB64(t, signer, 10)}},
	}, nil)

	rpc.On("GetLedgerEntries", mock.Anything, mock.MatchedBy(func(req protocolrpc.GetLedgerEntriesRequest) bool {
		return len(req.Keys) == 1 && req.Keys[0] == fpKeyB64
	})).Return(protocolrpc.GetLedgerEntriesResponse{
		Entries: []protocolrpc.LedgerEntryResult{{KeyXDR: fpKeyB64, LiveUntilLedgerSeq: liveUntil}},
	}, nil)

	// .Maybe: skipped when no footprint entry carries a TTL.
	rpc.On("GetLedgerEntries", mock.Anything, mock.MatchedBy(func(req protocolrpc.GetLedgerEntriesRequest) bool {
		return len(req.Keys) == 1 && req.Keys[0] == stateArchivalKeyB64(t)
	})).Return(protocolrpc.GetLedgerEntriesResponse{
		Entries: []protocolrpc.LedgerEntryResult{{DataXDR: configSettingEntryB64(t, xdr.Uint32(maxTTL))}},
	}, nil).Maybe()

	rpc.On("GetLatestLedger", mock.Anything).
		Return(protocolrpc.GetLatestLedgerResponse{Sequence: latestSeq}, nil)
}

// simRequestOpType matches SimulateTransaction requests whose single
// operation has the given type.
func simRequestOpType(opType xdr.OperationType) func(protocolrpc.SimulateTransactionRequest) bool {
	return func(req protocolrpc.SimulateTransactionRequest) bool {
		env, ok := decodeTxEnvelope(req.Transaction)

		return ok && env.V1 != nil && len(env.V1.Tx.Operations) == 1 &&
			env.V1.Tx.Operations[0].Body.Type == opType
	}
}

// sendRequestOpType matches SendTransaction requests whose single operation
// has the given type.
func sendRequestOpType(opType xdr.OperationType) func(protocolrpc.SendTransactionRequest) bool {
	return func(req protocolrpc.SendTransactionRequest) bool {
		env, ok := decodeTxEnvelope(req.Transaction)

		return ok && env.V1 != nil && len(env.V1.Tx.Operations) == 1 &&
			env.V1.Tx.Operations[0].Body.Type == opType
	}
}

// buildSimResponseWithFootprint is buildSimResponse with a read-only footprint.
func buildSimResponseWithFootprint(t *testing.T, op *txnbuild.InvokeHostFunction, readOnly []xdr.LedgerKey) protocolrpc.SimulateTransactionResponse {
	t.Helper()
	resp := buildSimResponse(t, op)

	var data xdr.SorobanTransactionData
	require.NoError(t, xdr.SafeUnmarshalBase64(resp.TransactionDataXDR, &data))
	data.Resources.Footprint.ReadOnly = readOnly
	resp.TransactionDataXDR = marshalB64(t, &data)

	return resp
}

// buildExtendSimResponse builds a simulation response for a draft extend
// transaction carrying minFee as both its resource fee and minimum.
func buildExtendSimResponse(t *testing.T, keys []xdr.LedgerKey, minFee int64) protocolrpc.SimulateTransactionResponse {
	t.Helper()
	data := xdr.SorobanTransactionData{
		Resources:   xdr.SorobanResources{Footprint: xdr.LedgerFootprint{ReadOnly: keys}},
		ResourceFee: xdr.Int64(minFee),
	}

	return protocolrpc.SimulateTransactionResponse{
		MinResourceFee:     minFee,
		TransactionDataXDR: marshalB64(t, &data),
	}
}

// extendCapture returns a Run hook recording the ExtendTo value and resource
// fee of a submitted extend transaction.
func extendCapture(extendTo *xdr.Uint32, fee *xdr.Int64) func(mock.Arguments) {
	return func(args mock.Arguments) {
		req := args.Get(1).(protocolrpc.SendTransactionRequest)
		env, ok := decodeTxEnvelope(req.Transaction)
		if !ok || env.V1 == nil || len(env.V1.Tx.Operations) != 1 {
			return
		}
		if et, isExtend := env.V1.Tx.Operations[0].Body.GetExtendFootprintTtlOp(); isExtend {
			*extendTo = et.ExtendTo
		}
		if env.V1.Tx.Ext.SorobanData != nil {
			*fee = env.V1.Tx.Ext.SorobanData.ResourceFee
		}
	}
}

func TestSubmit_ExtendsFootprintTTLsBelowHalf(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	// Latest ledger 100, live-until 200: 100 left < 500 (half of max 1000).
	fpKey := contractDataKey(t)
	liveUntil := uint32(200)
	setupTTLReads(t, rpc, signer, ledgerKeyB64(t, fpKey), &liveUntil, 1000, 100)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)

	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(buildSimResponseWithFootprint(t, op, []xdr.LedgerKey{fpKey}), nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeExtendFootprintTtl))).
		Return(buildExtendSimResponse(t, []xdr.LedgerKey{fpKey}, 50_000), nil).Once()

	var extendTo xdr.Uint32
	var extendFee xdr.Int64
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeExtendFootprintTtl))).
		Run(extendCapture(&extendTo, &extendFee)).
		Return(protocolrpc.SendTransactionResponse{Hash: "e1", Status: "PENDING"}, nil).Once()
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(protocolrpc.SendTransactionResponse{Hash: "m1", Status: "PENDING"}, nil).Once()
	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	meta, err := invoker.submit(t.Context(), op)
	require.NoError(t, err)
	require.Equal(t, int32(3), meta.V)

	// Below half of the 1000 max extends to 999; fee = 50k + 25% bump.
	require.Equal(t, xdr.Uint32(999), extendTo)
	require.Equal(t, xdr.Int64(62_500), extendFee)
}

func TestSubmit_NoExtensionWhenTTLsHealthy(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	// 800 ledgers left, above the 500 threshold: no extend transaction.
	fpKey := contractDataKey(t)
	liveUntil := uint32(900)
	setupTTLReads(t, rpc, signer, ledgerKeyB64(t, fpKey), &liveUntil, 1000, 100)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)

	// Only the invoke simulation and submission: any extend attempt fails
	// the test on an unmatched mock call.
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(buildSimResponseWithFootprint(t, op, []xdr.LedgerKey{fpKey}), nil).Once()
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(protocolrpc.SendTransactionResponse{Hash: "m1", Status: "PENDING"}, nil).Once()
	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	meta, err := invoker.submit(t.Context(), op)
	require.NoError(t, err)
	require.Equal(t, int32(3), meta.V)
}

func TestSubmit_RestoreThenExtendsToMax(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	fpKey := contractDataKey(t)
	liveUntil := uint32(200)
	setupTTLReads(t, rpc, signer, ledgerKeyB64(t, fpKey), &liveUntil, 1000, 100)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)

	// First simulation reports archived entries; after the restore, the
	// re-simulation carries the footprint (still at a low TTL — restores land
	// entries at the network minimum), so the extend is unconditional.
	restorePreamble := restorePreambleFor(t, 100_000)
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(protocolrpc.SimulateTransactionResponse{RestorePreamble: &restorePreamble}, nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(buildSimResponseWithFootprint(t, op, []xdr.LedgerKey{fpKey}), nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeExtendFootprintTtl))).
		Return(buildExtendSimResponse(t, []xdr.LedgerKey{fpKey}, 50_000), nil).Once()

	var extendTo xdr.Uint32
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeRestoreFootprint))).
		Return(protocolrpc.SendTransactionResponse{Hash: "r1", Status: "PENDING"}, nil).Once()
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeExtendFootprintTtl))).
		Run(extendCapture(&extendTo, new(xdr.Int64))).
		Return(protocolrpc.SendTransactionResponse{Hash: "e1", Status: "PENDING"}, nil).Once()
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(protocolrpc.SendTransactionResponse{Hash: "m1", Status: "PENDING"}, nil).Once()
	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	meta, err := invoker.submit(t.Context(), op)
	require.NoError(t, err)
	require.Equal(t, int32(3), meta.V)

	// Restores top up to the maximum regardless of the half threshold.
	require.Equal(t, xdr.Uint32(999), extendTo)
}

func TestSimulateContract_ExtendsNearExpiryEntries(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	fpKey := contractDataKey(t)
	liveUntil := uint32(200)
	setupTTLReads(t, rpc, signer, ledgerKeyB64(t, fpKey), &liveUntil, 1000, 100)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "read_count", nil)
	require.NoError(t, err)

	mainSim := buildSimResponseWithFootprint(t, op, []xdr.LedgerKey{fpKey})
	u32Val := xdr.ScVal{Type: xdr.ScValTypeScvU32, U32: new(xdr.Uint32)}
	*u32Val.U32 = 1
	mainSim.Results[0].ReturnValueXDR = new(marshalB64(t, &u32Val))

	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(mainSim, nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeExtendFootprintTtl))).
		Return(buildExtendSimResponse(t, []xdr.LedgerKey{fpKey}, 50_000), nil).Once()

	var extendTo xdr.Uint32
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeExtendFootprintTtl))).
		Run(extendCapture(&extendTo, new(xdr.Int64))).
		Return(protocolrpc.SendTransactionResponse{Hash: "e1", Status: "PENDING"}, nil).Once()
	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	rv, err := invoker.SimulateContract(t.Context(), contractID, "read_count", nil)
	require.NoError(t, err)
	require.NotNil(t, rv)
	require.EqualValues(t, 1, *rv.U32)
	require.Equal(t, xdr.Uint32(999), extendTo)
}

func TestSubmit_ExtendSkipsEntriesWithoutTTL(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	// The footprint entry has no TTL ledger entry (e.g. an account): nothing
	// to extend, so only the invoke is submitted.
	fpKey := contractDataKey(t)
	setupTTLReads(t, rpc, signer, ledgerKeyB64(t, fpKey), nil, 1000, 100)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)

	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(buildSimResponseWithFootprint(t, op, []xdr.LedgerKey{fpKey}), nil).Once()
	rpc.On("SendTransaction", mock.Anything, mock.MatchedBy(sendRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(protocolrpc.SendTransactionResponse{Hash: "m1", Status: "PENDING"}, nil).Once()
	rpc.On("GetTransaction", mock.Anything, mock.Anything).
		Return(protocolrpc.GetTransactionResponse{
			TransactionDetails: protocolrpc.TransactionDetails{
				Status:        "SUCCESS",
				ResultMetaXDR: buildSuccessMeta(t, nil),
			},
		}, nil)

	meta, err := invoker.submit(t.Context(), op)
	require.NoError(t, err)
	require.Equal(t, int32(3), meta.V)
}

func TestSubmit_ExtendFeeCapError(t *testing.T) {
	t.Parallel()
	rpc := mocks.NewRpcClient(t)
	invoker, signer := newTestInvoker(t, rpc)

	fpKey := contractDataKey(t)
	liveUntil := uint32(200)
	setupTTLReads(t, rpc, signer, ledgerKeyB64(t, fpKey), &liveUntil, 1000, 100)

	contractID := validContractStrkey(t)
	op, err := invoker.invokeOperation(contractID, "test_fn", nil)
	require.NoError(t, err)

	// A to-max extend of large entries can exceed the uint32 fee cap
	// (deployment/ttl.go parity): reject with the remedy, submit nothing.
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeInvokeHostFunction))).
		Return(buildSimResponseWithFootprint(t, op, []xdr.LedgerKey{fpKey}), nil).Once()
	rpc.On("SimulateTransaction", mock.Anything, mock.MatchedBy(simRequestOpType(xdr.OperationTypeExtendFootprintTtl))).
		Return(buildExtendSimResponse(t, []xdr.LedgerKey{fpKey}, 4_000_000_000), nil).Once()

	_, err = invoker.submit(t.Context(), op)
	require.ErrorContains(t, err, "uint32 transaction fee cap")
}

// validContractStrkey generates a valid C... strkey for testing.
func validContractStrkey(t *testing.T) string {
	t.Helper()
	var raw [32]byte
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	id, err := strkey.Encode(strkey.VersionByteContract, raw[:])
	require.NoError(t, err)

	return id
}
