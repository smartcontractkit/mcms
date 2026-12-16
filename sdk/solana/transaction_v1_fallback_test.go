package solana

import (
	"context"
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/gagliardetto/solana-go"
	computebudget "github.com/gagliardetto/solana-go/programs/compute-budget"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/smartcontractkit/chainlink-ccip/chains/solana/utils/fees"

	"github.com/smartcontractkit/mcms/types"
)

// testInstruction is an instruction of the given data size with a few distinct accounts, like an MCM execute.
func testInstruction(t *testing.T, dataSize int) solana.Instruction {
	t.Helper()
	accounts := make(solana.AccountMetaSlice, 0, 6)
	for range 6 {
		accounts = append(accounts, solana.Meta(solana.NewWallet().PublicKey()).WRITE())
	}

	return solana.NewInstruction(solana.NewWallet().PublicKey(), accounts, make([]byte, dataSize))
}

func fallbackOptions(v1Fallback bool) *sendTransactionOptions {
	return &sendTransactionOptions{
		computeUnitLimit: fees.ComputeUnitLimit(computebudget.MAX_COMPUTE_UNIT_LIMIT),
		computeUnitPrice: fees.ComputeUnitPrice(1_000),
		v1Fallback:       v1Fallback,
	}
}

// signAndMarshal signs the transaction and returns its wire bytes, as the RPC would receive them.
func signAndMarshal(t *testing.T, tx *solana.Transaction, payer solana.PrivateKey) []byte {
	t.Helper()
	_, err := tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(payer.PublicKey()) {
			return &payer
		}

		return nil
	})
	require.NoError(t, err)
	wire, err := tx.MarshalBinary()
	require.NoError(t, err)

	return wire
}

func TestBuildTransaction_SmallStaysLegacy(t *testing.T) {
	t.Parallel()
	payer := solana.NewWallet().PrivateKey

	tx, err := buildTransaction([]solana.Instruction{testInstruction(t, 100)}, solana.Hash{1}, payer.PublicKey(), fallbackOptions(true))
	require.NoError(t, err)

	require.Equal(t, solana.MessageVersionLegacy, tx.Message.GetVersion())
	// the compute budget instructions are kept, as before this change
	require.Len(t, tx.Message.Instructions, 3)
	wire := signAndMarshal(t, tx, payer)
	require.LessOrEqual(t, len(wire), maxLegacyTransactionSize)
	size, err := signedTransactionSize(tx)
	require.NoError(t, err)
	require.Len(t, wire, size)
}

func TestBuildTransaction_LargeBecomesV1(t *testing.T) {
	t.Parallel()
	payer := solana.NewWallet().PrivateKey
	ix := testInstruction(t, 1_500)

	tx, err := buildTransaction([]solana.Instruction{ix}, solana.Hash{1}, payer.PublicKey(), fallbackOptions(true))
	require.NoError(t, err)

	require.Equal(t, solana.MessageVersionV1, tx.Message.GetVersion())
	// no ComputeBudget instructions: v1 rejects them, the budget goes in the inline config
	require.Len(t, tx.Message.Instructions, 1)
	for _, compiled := range tx.Message.Instructions {
		program, programErr := tx.Message.Program(compiled.ProgramIDIndex)
		require.NoError(t, programErr)
		require.False(t, program.Equals(solana.ComputeBudget))
	}

	wire := signAndMarshal(t, tx, payer)
	require.Equal(t, byte(0x81), wire[0], "v1 wire prefix")
	require.Greater(t, len(wire), maxLegacyTransactionSize)
	require.LessOrEqual(t, len(wire), solana.MaxTransactionSizeV1)
	size, err := signedTransactionSize(tx)
	require.NoError(t, err)
	require.Len(t, wire, size)

	// the wire bytes decode back to the same v1 transaction, as GetTransaction will return it
	decoded, err := solana.TransactionFromBytes(wire)
	require.NoError(t, err)
	require.Equal(t, solana.MessageVersionV1, decoded.Message.GetVersion())
	require.Equal(t, tx.Signatures, decoded.Signatures)
	require.NoError(t, decoded.VerifySignatures())
}

func TestBuildTransaction_FallbackDisabledKeepsLegacy(t *testing.T) {
	t.Parallel()
	payer := solana.NewWallet().PrivateKey

	tx, err := buildTransaction([]solana.Instruction{testInstruction(t, 1_500)}, solana.Hash{1}, payer.PublicKey(), fallbackOptions(false))
	require.NoError(t, err)

	// unchanged behavior: the RPC rejects it as too large, as it did before
	require.Equal(t, solana.MessageVersionLegacy, tx.Message.GetVersion())
	require.Greater(t, len(signAndMarshal(t, tx, payer)), maxLegacyTransactionSize)
}

func TestBuildTransaction_TooLargeForV1(t *testing.T) {
	t.Parallel()
	payer := solana.NewWallet().PrivateKey

	_, err := buildTransaction([]solana.Instruction{testInstruction(t, 5_000)}, solana.Hash{1}, payer.PublicKey(), fallbackOptions(true))
	require.ErrorContains(t, err, "too large")
}

func TestV1TransactionConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		limit     fees.ComputeUnitLimit
		price     fees.ComputeUnitPrice
		wantLimit uint32
		wantFee   *uint64
	}{
		{name: "no price, no fee", limit: 200_000, wantLimit: 200_000},
		{name: "no limit uses the maximum", wantLimit: computebudget.MAX_COMPUTE_UNIT_LIMIT},
		// 1_000 µlamports × 1_400_000 CU = 1_400 lamports
		{name: "exact fee", limit: 1_400_000, price: 1_000, wantLimit: 1_400_000, wantFee: ptr(uint64(1_400))},
		// 1 µlamport × 1 CU rounds up to 1 lamport
		{name: "fee rounds up", limit: 1, price: 1, wantLimit: 1, wantFee: ptr(uint64(1))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			config := v1TransactionConfig(&sendTransactionOptions{computeUnitLimit: tt.limit, computeUnitPrice: tt.price})

			require.NotNil(t, config.ComputeUnitLimit)
			require.Equal(t, tt.wantLimit, *config.ComputeUnitLimit)
			require.NotNil(t, config.LoadedAccountsDataSizeLimit)
			require.Equal(t, uint32(maxLoadedAccountsDataSize), *config.LoadedAccountsDataSizeLimit)
			require.Equal(t, tt.wantFee, config.PriorityFee)
		})
	}
}

func TestSimulator_OversizedOperationIsSimulatedAsV1(t *testing.T) {
	t.Parallel()

	auth, err := solana.NewRandomPrivateKey()
	require.NoError(t, err)
	executor, client := newTestExecutor(t, auth, testChainSelector)
	simulator := NewSimulator(executor)

	ix := testInstruction(t, 1_500)
	data, err := ix.Data()
	require.NoError(t, err)
	tx, err := NewTransaction(ix.ProgramID().String(), data, nil, ix.Accounts(), "solana-testing", []string{})
	require.NoError(t, err)

	client.EXPECT().CallForInto(
		anyContext, mock.Anything, "getLatestBlockhash", []any{rpc.M{"commitment": rpc.CommitmentFinalized}},
	).RunAndReturn(func(_ context.Context, output any, _ string, _ []any) error {
		result, ok := output.(**rpc.GetLatestBlockhashResult)
		require.True(t, ok)
		*result = &rpc.GetLatestBlockhashResult{Value: &rpc.LatestBlockhashResult{Blockhash: solana.Hash{1}}}

		return nil
	}).Once()

	var wire []byte
	client.EXPECT().CallForInto(
		anyContext, mock.Anything, "simulateTransaction", mock.Anything,
	).RunAndReturn(func(_ context.Context, output any, _ string, params []any) error {
		encoded, ok := params[0].(string)
		require.True(t, ok)
		decoded, decodeErr := base64.StdEncoding.DecodeString(encoded)
		require.NoError(t, decodeErr)
		wire = decoded

		result, ok := output.(**rpc.SimulateTransactionResponse)
		require.True(t, ok)
		*result = &rpc.SimulateTransactionResponse{Value: &rpc.SimulateTransactionResult{}}

		return nil
	}).Once()

	err = simulator.SimulateOperation(context.Background(), types.ChainMetadata{
		MCMAddress: fmt.Sprintf("%s.%s", testMCMProgramID.String(), testPDASeed),
	}, types.Operation{Transaction: tx, ChainSelector: testChainSelector})
	require.NoError(t, err)

	// the RPC receives the v1 transaction that will be sent, not a legacy one over the cap
	require.NotEmpty(t, wire)
	require.Equal(t, byte(0x81), wire[0], "v1 wire prefix")
	require.Greater(t, len(wire), maxLegacyTransactionSize)
	require.LessOrEqual(t, len(wire), solana.MaxTransactionSizeV1)
}

func ptr[T any](v T) *T { return &v }
