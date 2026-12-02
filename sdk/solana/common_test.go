package solana

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/mcms/types"

	chainsel "github.com/smartcontractkit/chain-selectors"

	"github.com/ethereum/go-ethereum/common"
	"github.com/google/go-cmp/cmp"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/jsonrpc"

	cpiStubBindings "github.com/smartcontractkit/chainlink-ccip/chains/solana/gobindings/v0_1_1/external_program_cpi_stub"
	mcmBindings "github.com/smartcontractkit/chainlink-ccip/chains/solana/gobindings/v0_1_1/mcm"
	timelockBindings "github.com/smartcontractkit/chainlink-ccip/chains/solana/gobindings/v0_1_1/timelock"

	"github.com/smartcontractkit/mcms/sdk/solana/mocks"
)

var (
	testChainSelector     = types.ChainSelector(chainsel.SOLANA_DEVNET.Selector)
	testTimelockProgramID = solana.MustPublicKeyFromBase58("LoCoNsJFuhTkSQjfdDfn3yuwqhSYoPujmviRHVCzsqn")
	testMCMProgramID      = solana.MustPublicKeyFromBase58("6UmMZr5MEqiKWD5jqTJd1WCR5kT8oZuFYBLJFi1o6GQX")
	testCPIStubProgramID  = solana.MustPublicKeyFromBase58("4HeqEoSyfYpeC2goFLj9eHgkxV33mR5G7JYAbRsN14uQ")
	testOpID              = [32]byte{1, 2, 3, 4}
	testPDASeed           = PDASeed{'t', 'e', 's', 't', '-', 'm', 'c', 'm'}
	testTimelockSeed      = PDASeed{'t', 'e', 's', 't', '-', 't', 'i', 'm', 'e'}
	testRoot              = common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000000")
)

func TestFindSignerPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindSignerPDA(testMCMProgramID, testPDASeed)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("62gDM6BRLf2w1yXfmpePUTsuvbeBbu4QqdjV32wcc4UG")))
}

func TestFindConfigPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindConfigPDA(testMCMProgramID, testPDASeed)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("CiPYshUKNDV9i4p4MLaqXSRqYWtnMtW6b1aYjh4Lw9nP")))
}

func TestGetConfigSignersPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindConfigSignersPDA(testMCMProgramID, testPDASeed)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("EZJdMB7TCRcSTP6KMp1HPnzwNtW6wvqKXHLAZh1Jn81w")))
}

func TestFindRootMetadataPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindRootMetadataPDA(testMCMProgramID, testPDASeed)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("H45XH8Z1zpcLUHLLQzUwEgB1s3mZQcRvCYfcHriRcMxN")))
}

func TestFindExpiringRootAndOpCountPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindExpiringRootAndOpCountPDA(testMCMProgramID, testPDASeed)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("7nh2qGybwNRxL3zKpiSUzk2yc9CjCb5MhrB61B98hYZu")))
}

func TestFindRootSignaturesPDA(t *testing.T) {
	t.Parallel()
	authority, err := solana.PublicKeyFromBase58("LoCoNsJFuhTkSQjfdDfn3yuwqhSYoPujmviRHVCzsqn")
	require.NoError(t, err)

	pda, err := FindRootSignaturesPDA(testMCMProgramID, testPDASeed, testRoot, 1735689600, authority)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("98m4KuqTruBS7oXDm4Kzq43TmF1Lih3J6pHHZ6Lo9hty")))
}

func TestFindSeenSignedHashesPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindSeenSignedHashesPDA(testMCMProgramID, testPDASeed, testRoot, 1735689600)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("FxPYSHG9tm35T43zpAuVDdNY8uMPQfaaVBftxVrLyXVq")))
}

func TestFindTimelockConfigPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindTimelockConfigPDA(testTimelockProgramID, testPDASeed)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("GYWcPzXkdzY9DJLcbFs67phqyYzmJxeEKSTtqEoo8oKz")))
}

func TestFindTimelockOperationPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindTimelockOperationPDA(testTimelockProgramID, testPDASeed, testOpID)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("9kmDgWeckKVoW44YEp4MByUJXxxwjjxK52o1HyqSPTru")))
}

func TestFindTimelockBypasserOperationPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindTimelockBypasserOperationPDA(testTimelockProgramID, testPDASeed, testOpID)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("5mDicsfmjcDDUuaMkrBvWVf9fgDGmA9ahUdebSAM1Aid")))
}

func TestFindTimelockSignerPDA(t *testing.T) {
	t.Parallel()
	pda, err := FindTimelockSignerPDA(testTimelockProgramID, testPDASeed)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(pda, solana.MustPublicKeyFromBase58("2g4vS5Y9g5FKoBakfNTEQcoyuPxuqgiXhribGxE1Vrsb")))
}

func TestSendAndConfirm(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	commitmentType := rpc.CommitmentConfirmed
	auth, err := solana.NewRandomPrivateKey()
	require.NoError(t, err)
	mcmConfigPDA, err := FindConfigPDA(testMCMProgramID, testPDASeed)
	require.NoError(t, err)
	timelockConfigPDA, err := FindConfigPDA(testTimelockProgramID, testPDASeed)
	require.NoError(t, err)

	tests := []struct {
		name            string
		setup           func(*mocks.JSONRPCClient)
		builder         any
		opts            []sendTransactionOption
		wantSignature   string
		wantTransaction *rpc.GetTransactionResult
		wantErr         string
	}{
		{
			name:    "success: mcm instruction",
			builder: mcmBindings.NewAcceptOwnershipInstruction(testPDASeed, mcmConfigPDA, auth.PublicKey()),
			setup: func(mockJSONRPCClient *mocks.JSONRPCClient) {
				mockSolanaTransaction(t, mockJSONRPCClient, 10, 20,
					"KCXrjxMUkZ8mYmYB8uTKyCzHuAEHFwgRy7McRsrSPA9MndPjkPtsc2zA82ZKh9mBxB41REzghVMCTGLuNqWkzhp",
					ptrTo(solana.UnixTimeSeconds(1735689600)), nil)
			},
			wantSignature: "KCXrjxMUkZ8mYmYB8uTKyCzHuAEHFwgRy7McRsrSPA9MndPjkPtsc2zA82ZKh9mBxB41REzghVMCTGLuNqWkzhp",
			wantTransaction: &rpc.GetTransactionResult{
				Slot:        20,
				BlockTime:   ptrTo(solana.UnixTimeSeconds(1735689600)),
				Transaction: buildTransactionEnvelope(t, "KCXrjxMUkZ8mYmYB8uTKyCzHuAEHFwgRy7McRsrSPA9MndPjkPtsc2zA82ZKh9mBxB41REzghVMCTGLuNqWkzhp"),
				Meta:        &rpc.TransactionMeta{},
				Version:     1,
			},
		},
		{
			name:    "success: timelock instruction",
			builder: timelockBindings.NewAcceptOwnershipInstruction(testPDASeed, timelockConfigPDA, auth.PublicKey()),
			setup: func(mockJSONRPCClient *mocks.JSONRPCClient) {
				mockSolanaTransaction(t, mockJSONRPCClient, 10, 30,
					"3GfwA3NeeTATEUoSjySsLGfhDX2NAhbfzrcPqEofE6fYbyRtxHXQTcprmxC8wfenck624UXXkd2NHNeBU6Qe7z3t",
					ptrTo(solana.UnixTimeSeconds(1735689600)), nil)
			},
			wantSignature: "3GfwA3NeeTATEUoSjySsLGfhDX2NAhbfzrcPqEofE6fYbyRtxHXQTcprmxC8wfenck624UXXkd2NHNeBU6Qe7z3t",
			wantTransaction: &rpc.GetTransactionResult{
				Slot:        30,
				BlockTime:   ptrTo(solana.UnixTimeSeconds(1735689600)),
				Transaction: buildTransactionEnvelope(t, "3GfwA3NeeTATEUoSjySsLGfhDX2NAhbfzrcPqEofE6fYbyRtxHXQTcprmxC8wfenck624UXXkd2NHNeBU6Qe7z3t"),
				Meta:        &rpc.TransactionMeta{},
				Version:     1,
			},
		},
		{
			name:    "failure: unsupported instruction builder error",
			builder: cpiStubBindings.NewEmptyInstruction(),
			setup:   func(mockJSONRPCClient *mocks.JSONRPCClient) {},
			wantErr: "unable to validate and build instruction: unsupported instruction builder: ",
		},
		{
			name:    "failure: ValidateAndBuild error",
			builder: &invalidTestInstruction{},
			setup:   func(mockJSONRPCClient *mocks.JSONRPCClient) {},
			wantErr: "unable to validate and build instruction: validate and build error",
		},
		{
			name:    "failure: sendAndConfirm error",
			builder: mcmBindings.NewAcceptOwnershipInstruction(testPDASeed, mcmConfigPDA, auth.PublicKey()),
			setup: func(mockJSONRPCClient *mocks.JSONRPCClient) {
				mockSolanaTransaction(t, mockJSONRPCClient, 10, 20,
					"NyH6sKKEbAMjxzG9qLTcwd1yEmv46Z94XmH5Pp9AXJps8EofvpPdUn5bp7rzKnztWmxskBiVRnp4DwaHujhHvFh",
					nil, errors.New("send and confirm error"))
			},
			opts:    []sendTransactionOption{WithRetries(1)},
			wantErr: "unable to send instruction: send and confirm error",
		},
		{
			name:    "failure: sendAndConfirm error - nil Meta",
			builder: mcmBindings.NewAcceptOwnershipInstruction(testPDASeed, mcmConfigPDA, auth.PublicKey()),
			setup: func(mockJSONRPCClient *mocks.JSONRPCClient) {
				mockSolanaTransaction(t, mockJSONRPCClient, 10, 20,
					"NyH6sKKEbAMjxzG9qLTcwd1yEmv46Z94XmH5Pp9AXJps8EofvpPdUn5bp7rzKnztWmxskBiVRnp4DwaHujhHvFh",
					nil, nil, withSolanaTransactionMeta(nil))
			},
			opts:    []sendTransactionOption{WithRetries(1)},
			wantErr: "transaction meta is nil for transaction",
		},
		{
			name:    "failure: sendAndConfirm error - Meta.Err",
			builder: mcmBindings.NewAcceptOwnershipInstruction(testPDASeed, mcmConfigPDA, auth.PublicKey()),
			setup: func(mockJSONRPCClient *mocks.JSONRPCClient) {
				txMeta := &rpc.TransactionMeta{
					Err: errors.New("solana transaction meta error"),
				}

				mockSolanaTransaction(t, mockJSONRPCClient, 10, 20,
					"NyH6sKKEbAMjxzG9qLTcwd1yEmv46Z94XmH5Pp9AXJps8EofvpPdUn5bp7rzKnztWmxskBiVRnp4DwaHujhHvFh",
					nil, nil, withSolanaTransactionMeta(txMeta))
			},
			opts:    []sendTransactionOption{WithRetries(1)},
			wantErr: "unable to send instruction: transaction failed: &{Err:solana transaction meta error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockJSONRPCClient := mocks.NewJSONRPCClient(t)
			client := rpc.NewWithCustomRPCClient(mockJSONRPCClient)
			tt.setup(mockJSONRPCClient)

			gotSignature, gotTransaction, err := sendAndConfirm(ctx, client, auth, tt.builder, commitmentType, tt.opts...)

			if tt.wantErr == "" {
				require.NoError(t, err)
				require.Equal(t, tt.wantSignature, gotSignature)
				require.Equal(t, tt.wantTransaction, gotTransaction)
			} else {
				require.Empty(t, gotSignature)
				require.Nil(t, gotTransaction)
				require.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}

func TestSendTransaction(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	auth, err := solana.NewRandomPrivateKey()
	require.NoError(t, err)
	mcmConfigPDA, err := FindConfigPDA(testMCMProgramID, testPDASeed)
	require.NoError(t, err)
	instruction, err := mcmBindings.NewAcceptOwnershipInstruction(testPDASeed, mcmConfigPDA, auth.PublicKey()).ValidateAndBuild()
	require.NoError(t, err)

	signature := "KCXrjxMUkZ8mYmYB8uTKyCzHuAEHFwgRy7McRsrSPA9MndPjkPtsc2zA82ZKh9mBxB41REzghVMCTGLuNqWkzhp"
	simulationErr := &jsonrpc.RPCError{
		Code:    -32002,
		Message: "Transaction simulation failed: Error processing Instruction 0: custom program error: 0x1",
		Data: map[string]any{
			"err": map[string]any{"InstructionError": []any{float64(0), map[string]any{"Custom": float64(1)}}},
			"logs": []any{
				"Program 11111111111111111111111111111111 invoke [1]",
				"Program log: Instruction: InitializeOperation",
				"",
				"Program log: Create",
				"Program log: Allocate space",
				"Program log: Assign",
				"Transfer: insufficient lamports 0, need 2039280",
			},
		},
	}
	blockhashNotFoundErr := &jsonrpc.RPCError{
		Code:    -32002,
		Message: "Transaction simulation failed: Blockhash not found",
		Data:    map[string]any{"err": "BlockhashNotFound", "logs": []any{}},
	}
	nodeBehindErr := &jsonrpc.RPCError{Code: -32005, Message: "Node is behind by 42 slots"}
	alreadyProcessedErr := &jsonrpc.RPCError{
		Code:    -32002,
		Message: "Transaction simulation failed: This transaction has already been processed",
		Data:    map[string]any{"err": "AlreadyProcessed", "logs": []any{}},
	}
	invalidParamsErr := &jsonrpc.RPCError{
		Code:    -32602,
		Message: "invalid transaction: Transaction failed to sanitize accounts offsets correctly",
	}

	// The blockhash from mockGetLatestBlockhash is valid until block height 10.
	const lastValid = 10
	notLanded := func(client *mocks.JSONRPCClient) { mockSignatureStatus(t, client, 0, "") }
	notExpired := func(client *mocks.JSONRPCClient) {
		mockGetBlockHeight(t, client, rpc.CommitmentConfirmed, lastValid-5)
	}
	confirmed := func(client *mocks.JSONRPCClient) {
		mockConfirmTransaction(t, client, 20, signature, nil, &rpc.TransactionMeta{})
	}

	tests := []struct {
		name             string
		retries          int
		preflightRetries int // 0 means 3
		setup            func(*mocks.JSONRPCClient)
		wantSends        int
		wantErr          []string
		wantNoErr        []string
		wantErrIs        error
		wantCode         int // 0 skips the errors.As check
	}{
		{
			name:    "success: transient errors are resent with the same signature",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, errors.New("connection reset by peer"))
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, nodeBehindErr)
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, nil)
				confirmed(client)
			},
			wantSends: 3,
		},
		{
			name:    "success: BlockhashNotFound resends the same signed transaction without a new blockhash",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil) // .Once(): a second blockhash request fails the test
				mockSendTransactionCall(t, client, blockhashNotFoundErr)
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, nil)
				confirmed(client)
			},
			wantSends: 2,
		},
		{
			name:    "success: AlreadyProcessed after a lost response is treated as sent",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, errors.New("context deadline exceeded"))
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, alreadyProcessedErr)
				confirmed(client)
			},
			wantSends: 2,
		},
		{
			name:    "success: accepted transaction is resent until it is confirmed",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, nil)
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, nodeBehindErr) // ignored once a send was accepted
				mockSignatureStatus(t, client, 20, rpc.ConfirmationStatusProcessed)
				notExpired(client)
				mockSendTransactionCall(t, client, nil)
				confirmed(client)
			},
			wantSends: 3,
		},
		{
			name:    "success: preflight failure from a lagging node clears on resend",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, simulationErr)
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, nil)
				confirmed(client)
			},
			wantSends: 2,
		},
		{
			name:             "success: preflight failure, but an earlier send already landed",
			retries:          500,
			preflightRetries: 1,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, simulationErr)
				mockSignatureStatus(t, client, 20, rpc.ConfirmationStatusProcessed)
				confirmed(client)
			},
			wantSends: 1,
		},
		{
			name:    "success: blockhash expired, but the transaction landed",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, nil)
				notLanded(client)
				mockGetBlockHeight(t, client, rpc.CommitmentConfirmed, lastValid+1)
				mockGetBlockHeight(t, client, rpc.CommitmentFinalized, lastValid+1)
				mockSignatureStatus(t, client, 20, rpc.ConfirmationStatusFinalized)
				mockGetTransaction(t, client, 20, signature, nil, &rpc.TransactionMeta{})
			},
			wantSends: 1,
		},
		{
			name:    "failure: invalid params returns after one send",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, invalidParamsErr)
			},
			wantSends: 1,
			wantErr:   []string{"rpc error -32602: invalid transaction: Transaction failed to sanitize accounts offsets correctly"},
			wantNoErr: []string{"attempts"},
			wantCode:  -32602,
		},
		{
			name:             "failure: simulation error with one preflight attempt returns after one send",
			retries:          500,
			preflightRetries: 1,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, simulationErr)
				notLanded(client)
			},
			wantSends: 1,
			wantErr:   []string{"rpc error -32002: Transaction simulation failed"},
			wantNoErr: []string{"attempts"},
			wantCode:  -32002,
		},
		{
			name:    "failure: simulation error stops after the preflight retries with readable logs",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, simulationErr)
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, simulationErr)
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, simulationErr)
				notLanded(client)
			},
			wantSends: 3,
			wantErr: []string{
				"send transaction failed after 3 attempts: " +
					"rpc error -32002: Transaction simulation failed: Error processing Instruction 0: custom program error: 0x1",
				`err: {"InstructionError":[0,{"Custom":1}]}`,
				"logs: Program log: Instruction: InitializeOperation; Program log: Create; Program log: Allocate space; " +
					"Program log: Assign; Transfer: insufficient lamports 0, need 2039280",
			},
			wantNoErr: []string{"(*jsonrpc.RPCError)", "invoke [1]", "first error"},
			wantCode:  -32002,
		},
		{
			name:    "failure: blockhash expires without the transaction landing",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, nodeBehindErr)
				notLanded(client)
				mockGetBlockHeight(t, client, rpc.CommitmentConfirmed, lastValid+1)
				mockGetBlockHeight(t, client, rpc.CommitmentFinalized, lastValid) // finalized lags behind
				mockGetBlockHeight(t, client, rpc.CommitmentFinalized, lastValid+1)
				notLanded(client)
			},
			wantSends: 1,
			wantErr: []string{
				"transaction expired without landing: signature ",
				"last valid block height 10 (send error: rpc error -32005: Node is behind by 42 slots)",
			},
			wantErrIs: ErrTransactionExpired,
		},
		{
			name:    "failure: sends run out, then the expiry check keeps the first and last errors",
			retries: 2,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, lastValid, nil)
				mockSendTransactionCall(t, client, nodeBehindErr)
				notLanded(client)
				notExpired(client)
				mockSendTransactionCall(t, client, blockhashNotFoundErr)
				notLanded(client)
				notExpired(client)
				mockGetBlockHeight(t, client, rpc.CommitmentFinalized, lastValid+1)
				notLanded(client)
			},
			wantSends: 2,
			wantErr: []string{
				"transaction expired without landing",
				"first send error: rpc error -32005: Node is behind by 42 slots",
				"last send error: rpc error -32002: Transaction simulation failed: Blockhash not found; err: BlockhashNotFound",
			},
			wantErrIs: ErrTransactionExpired,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockJSONRPCClient := mocks.NewJSONRPCClient(t)
			client := rpc.NewWithCustomRPCClient(mockJSONRPCClient)
			tt.setup(mockJSONRPCClient)

			preflightRetries := tt.preflightRetries
			if preflightRetries == 0 {
				preflightRetries = 3
			}
			noWaits := func(opts *sendTransactionOptions) {
				opts.preflightRetries = preflightRetries
				opts.resendInterval = 0
			}

			got, err := sendTransaction(ctx, client, []solana.Instruction{instruction}, auth, rpc.CommitmentConfirmed,
				WithRetries(tt.retries), WithDelay(0), noWaits)

			// Every send must carry the same signed transaction: it is never signed again.
			sent := sentTransactions(t, mockJSONRPCClient)
			require.Len(t, sent, tt.wantSends)
			for _, tx := range sent[1:] {
				require.Equal(t, sent[0], tx)
			}

			if len(tt.wantErr) == 0 {
				require.NoError(t, err)
				require.NotNil(t, got)

				return
			}

			require.Error(t, err)
			require.Nil(t, got)
			for _, want := range tt.wantErr {
				require.ErrorContains(t, err, want)
			}
			for _, notWant := range tt.wantNoErr {
				require.NotContains(t, err.Error(), notWant)
			}
			if tt.wantErrIs != nil {
				require.ErrorIs(t, err, tt.wantErrIs)
			}
			if tt.wantCode != 0 {
				var rpcErr *jsonrpc.RPCError
				require.ErrorAs(t, err, &rpcErr)
				require.Equal(t, tt.wantCode, rpcErr.Code)
			}
		})
	}
}

// ----- helpers -----

type invalidTestInstruction struct{}

func (*invalidTestInstruction) ValidateAndBuild() (*mcmBindings.Instruction, error) {
	return nil, errors.New("validate and build error ")
}

func buildTransactionEnvelope(t *testing.T, signature string) *rpc.TransactionResultEnvelope {
	t.Helper()

	var transactionEnvelope rpc.TransactionResultEnvelope
	err := transactionEnvelope.UnmarshalJSON([]byte(`{
		"signatures": ["` + signature + `"],
		"message": {}
	}`))
	require.NoError(t, err)

	return &transactionEnvelope
}
