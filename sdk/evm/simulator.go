package evm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"

	"github.com/smartcontractkit/mcms/sdk/evm/bindings"
	"github.com/smartcontractkit/mcms/types"
)

type Simulator struct {
	*Encoder
	*Inspector
}

func NewSimulator(encoder *Encoder, client ContractDeployBackend) (*Simulator, error) {
	if encoder == nil {
		return nil, errors.New("Simulator was created without an encoder")
	}

	if client == nil {
		return nil, errors.New("Simulator was created without an inspector")
	}

	return &Simulator{
		Encoder:   encoder,
		Inspector: NewInspector(client),
	}, nil
}

func (s *Simulator) SimulateSetRoot(
	ctx context.Context,
	originCaller string, // TODO: do we need this or can we just use a random address?
	metadata types.ChainMetadata,
	proof []common.Hash,
	root [32]byte,
	validUntil uint32,
	sortedSignatures []types.Signature,
) error {
	bindMeta, err := s.ToGethRootMetadata(ctx, metadata)
	if err != nil {
		return err
	}

	abi, err := bindings.ManyChainMultiSigMetaData.GetAbi()
	if err != nil {
		return err
	}

	data, err := abi.Pack(
		"setRoot",
		root,
		validUntil,
		bindMeta,
		transformHashes(proof),
		transformSignatures(sortedSignatures),
	)
	if err != nil {
		return err
	}

	mcmAddr := common.HexToAddress(metadata.MCMAddress)
	_, err = s.client.CallContract(ctx, ethereum.CallMsg{
		From:  common.HexToAddress(originCaller),
		To:    &mcmAddr,
		Value: big.NewInt(0),
		Data:  data,
	}, nil)

	return err
}

func (s *Simulator) SimulateOperation(
	ctx context.Context,
	metadata types.ChainMetadata,
	operation types.Operation,
) error {
	if s.Encoder == nil {
		return errors.New("Simulator was created without an encoder")
	}

	if s.Inspector == nil {
		return errors.New("Simulator was created without an inspector")
	}

	// Unmarshal the AdditionalFields from the operation
	var additionalFields AdditionalFields
	if err := json.Unmarshal(operation.Transaction.AdditionalFields, &additionalFields); err != nil {
		return err
	}

	toAddr := common.HexToAddress(operation.Transaction.To)
	code, err := s.client.CodeAt(ctx, toAddr, nil)
	if err != nil {
		return err
	}
	if len(code) == 0 {
		// Keep EVM semantics for all chains: CALL to an account without code
		// succeeds unless a value transfer has insufficient balance.
		//
		// This is handled locally because TRON's TRE JSON-RPC rejects eth_call
		// to an EOA with "Smart contract is not exist". The branch is generic,
		// not TRON-specific, and preserves standard EVM behavior on every chain.
		if additionalFields.Value != nil && additionalFields.Value.Sign() > 0 {
			from := common.HexToAddress(metadata.MCMAddress)
			balanceReader, ok := s.client.(interface {
				BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error)
			})
			if !ok {
				return errors.New("client does not support balance reads for value-transfer simulation")
			}
			balance, err := balanceReader.BalanceAt(ctx, from, nil)
			if err != nil {
				return fmt.Errorf("failed to read balance for %s: %w", from, err)
			}
			if balance.Cmp(additionalFields.Value) < 0 {
				return fmt.Errorf("insufficient balance for value transfer: have %s, need %s", balance, additionalFields.Value)
			}
		}
		return nil
	}

	_, err = s.client.CallContract(ctx, ethereum.CallMsg{
		From:  common.HexToAddress(metadata.MCMAddress),
		To:    &toAddr,
		Value: additionalFields.Value,
		Data:  operation.Transaction.Data,
	}, nil)

	return err
}

// func (e *EVMSimulator) SimulateChain(
// 	url string,
// ) error {
// 	anvilContainer, err := client.StartAnvil(
// 		[]string{
// 			"--fork-url", url,
// 		},
// 	)
// 	if err != nil {
// 		return err
// 	}

// 	anvilClient := client.NewRPCClient(anvilContainer.URL, nil) // TODO: headers
// 	anvilClient.AnvilSetStorageAt()
// 	return nil
// }
