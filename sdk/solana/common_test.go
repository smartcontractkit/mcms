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

	tests := []struct {
		name      string
		retries   int
		setup     func(*mocks.JSONRPCClient)
		wantErr   []string
		wantNoErr []string
		wantCode  int
	}{
		{
			name:    "success: transient error is retried",
			retries: 3,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, 10, nil)
				mockSendTransactionCall(t, client, errors.New("connection reset by peer"))
				mockSendTransactionCall(t, client, nodeBehindErr)
				mockSendTransactionCall(t, client, nil)
				mockConfirmTransaction(t, client, 20, signature, nil, &rpc.TransactionMeta{})
			},
		},
		{
			name:    "success: expired blockhash is refreshed and retried",
			retries: 3,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, 10, nil)
				mockSendTransactionCall(t, client, blockhashNotFoundErr)
				mockGetLatestBlockhash(t, client, 11, nil)
				mockSendTransactionCall(t, client, nil)
				mockConfirmTransaction(t, client, 20, signature, nil, &rpc.TransactionMeta{})
			},
		},
		{
			name:    "failure: simulation error returns after one send with readable logs",
			retries: 500,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, 10, nil)
				mockSendTransactionCall(t, client, simulationErr) // .Once(): a second send fails the test
			},
			wantErr: []string{
				"rpc error -32002: Transaction simulation failed: Error processing Instruction 0: custom program error: 0x1",
				`err: {"InstructionError":[0,{"Custom":1}]}`,
				"logs: Program log: Instruction: InitializeOperation; Program log: Create; Program log: Allocate space; " +
					"Program log: Assign; Transfer: insufficient lamports 0, need 2039280",
			},
			wantNoErr: []string{"(*jsonrpc.RPCError)", "invoke [1]"},
			wantCode:  -32002,
		},
		{
			name:    "failure: retries run out and the first error is kept",
			retries: 2,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, 10, nil)
				mockSendTransactionCall(t, client, nodeBehindErr)
				mockSendTransactionCall(t, client, blockhashNotFoundErr)
				mockGetLatestBlockhash(t, client, 11, nil)
			},
			wantErr: []string{
				"send transaction failed after 2 attempts",
				"first error: rpc error -32005: Node is behind by 42 slots",
				"last error: rpc error -32002: Transaction simulation failed: Blockhash not found; err: BlockhashNotFound",
			},
			wantCode: -32005,
		},
		{
			name:    "failure: retries run out with the same error",
			retries: 2,
			setup: func(client *mocks.JSONRPCClient) {
				mockGetLatestBlockhash(t, client, 10, nil)
				mockSendTransactionCall(t, client, nodeBehindErr)
				mockSendTransactionCall(t, client, nodeBehindErr)
			},
			wantErr:   []string{"send transaction failed after 2 attempts: rpc error -32005: Node is behind by 42 slots"},
			wantNoErr: []string{"first error"},
			wantCode:  -32005,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockJSONRPCClient := mocks.NewJSONRPCClient(t)
			client := rpc.NewWithCustomRPCClient(mockJSONRPCClient)
			tt.setup(mockJSONRPCClient)

			got, err := sendTransaction(ctx, client, []solana.Instruction{instruction}, auth, rpc.CommitmentConfirmed,
				WithRetries(tt.retries), WithDelay(0))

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
			var rpcErr *jsonrpc.RPCError
			require.ErrorAs(t, err, &rpcErr)
			require.Equal(t, tt.wantCode, rpcErr.Code)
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
