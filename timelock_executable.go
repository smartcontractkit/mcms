package mcms

import (
	"context"
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"

	"github.com/smartcontractkit/mcms/sdk"
	"github.com/smartcontractkit/mcms/types"
)

// TimelockExecutable is a struct that represents a proposal that can be executed
// with a timelock. It contains all the information required to call executeBatch
// for scheduled calls
type TimelockExecutable struct {
	proposal     *TimelockProposal
	predecessors []common.Hash
	executors    map[types.ChainSelector]sdk.TimelockExecutor
}

// NewTimelockExecutable creates a new TimelockExecutable from a proposal and a map of executors.
func NewTimelockExecutable(
	ctx context.Context,
	proposal *TimelockProposal,
	executors map[types.ChainSelector]sdk.TimelockExecutor,
) (*TimelockExecutable, error) {
	if proposal.Action != types.TimelockActionSchedule {
		return nil, errors.New("TimelockExecutable can only be created from a TimelockProposal with action 'schedule'")
	}

	te := &TimelockExecutable{
		proposal:  proposal,
		executors: executors,
	}

	// setPredecessors populates t.predecessors[chainSelector] = []common.Hash
	// (one array per chain). The 0th element is zero-hash, the 1st is the
	// operationID for that chain's 1st operation, etc.
	err := te.setPredecessors(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to set predecessors: %w", err)
	}

	return te, nil
}

func (t *TimelockExecutable) GetOpID(ctx context.Context, opIdx int, bop types.BatchOperation, selector types.ChainSelector) (common.Hash, error) {
	return t.proposal.OperationID(ctx, opIdx)
}

// IsReady checks if ALL the operations in the proposal are ready
// for execution.
// Note: there is some edge cases here where some operations are ready
// but others are not. This is not handled here. Regardless, execution
// should not begin until all operations are ready.
func (t *TimelockExecutable) IsReady(ctx context.Context) error {
	// Check readiness for each global operation in the proposal
	for globalIndex := range t.proposal.Operations {
		err := t.IsOperationReady(ctx, globalIndex)
		if err != nil {
			return err
		}
	}

	return nil
}

// IsChainReady checks if the chain is ready for execution.
func (t *TimelockExecutable) IsChainReady(ctx context.Context, chainSelector types.ChainSelector) error {
	// Check readiness for each global operation in the proposal
	for globalIndex, op := range t.proposal.Operations {
		if op.ChainSelector == chainSelector {
			err := t.IsOperationReady(ctx, globalIndex)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *TimelockExecutable) IsOperationReady(ctx context.Context, idx int) error {
	op := t.proposal.Operations[idx]

	cs := op.ChainSelector
	timelock := t.proposal.TimelockAddresses[cs]

	operationID, err := t.GetOpID(ctx, idx, op, cs)
	if err != nil {
		return fmt.Errorf("unable to get operation ID: %w", err)
	}

	isReady, err := t.executors[cs].IsOperationReady(ctx, timelock, operationID)
	if err != nil {
		return err
	}
	if !isReady {
		return &OperationNotReadyError{OpIndex: idx}
	}

	return nil
}

// IsChainPending checks if the chain is pending for execution.
func (t *TimelockExecutable) IsChainPending(ctx context.Context, chainSelector types.ChainSelector) error {
	// Check readiness for each global operation in the proposal
	for globalIndex, op := range t.proposal.Operations {
		if op.ChainSelector == chainSelector {
			err := t.IsOperationPending(ctx, globalIndex)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *TimelockExecutable) IsOperationPending(ctx context.Context, idx int) error {
	op := t.proposal.Operations[idx]

	cs := op.ChainSelector
	timelock := t.proposal.TimelockAddresses[cs]

	operationID, err := t.GetOpID(ctx, idx, op, cs)
	if err != nil {
		return fmt.Errorf("unable to get operation ID: %w", err)
	}

	isPending, err := t.executors[cs].IsOperationPending(ctx, timelock, operationID)
	if err != nil {
		return err
	}
	if !isPending {
		return &OperationNotPendingError{OpIndex: idx}
	}

	return nil
}

// IsChainDone checks if the chain is done executing
func (t *TimelockExecutable) IsChainDone(ctx context.Context, chainSelector types.ChainSelector) error {
	// Check readiness for each global operation in the proposal
	for globalIndex, op := range t.proposal.Operations {
		if op.ChainSelector == chainSelector {
			err := t.IsOperationDone(ctx, globalIndex)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *TimelockExecutable) IsOperationDone(ctx context.Context, idx int) error {
	op := t.proposal.Operations[idx]

	cs := op.ChainSelector
	timelock := t.proposal.TimelockAddresses[cs]

	operationID, err := t.GetOpID(ctx, idx, op, cs)
	if err != nil {
		return fmt.Errorf("unable to get operation ID: %w", err)
	}

	isDone, err := t.executors[cs].IsOperationDone(ctx, timelock, operationID)
	if err != nil {
		return err
	}
	if !isDone {
		return &OperationNotDoneError{OpIndex: idx}
	}

	return nil
}

// IsChainReadyOrDone checks if all operations in a chain are either ready
// or done.
func (t *TimelockExecutable) IsChainReadyOrDone(ctx context.Context, chainSelector types.ChainSelector) error {
	// Check readiness for each global operation in the proposal
	for globalIndex, op := range t.proposal.Operations {
		if op.ChainSelector == chainSelector {
			err := t.IsOperationReadyOrDone(ctx, globalIndex)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *TimelockExecutable) IsOperationReadyOrDone(ctx context.Context, idx int) error {
	op := t.proposal.Operations[idx]

	cs := op.ChainSelector
	timelock := t.proposal.TimelockAddresses[cs]

	operationID, err := t.GetOpID(ctx, idx, op, cs)
	if err != nil {
		return fmt.Errorf("unable to get operation ID: %w", err)
	}

	isReady, err := t.executors[cs].IsOperationReady(ctx, timelock, operationID)
	if err != nil {
		return err
	}
	if !isReady {
		isDone, err := t.executors[cs].IsOperationDone(ctx, timelock, operationID)
		if err != nil {
			return err
		}
		if !isDone {
			return &OperationNotReadyNorDoneError{OpIndex: idx}
		}
	}

	return nil
}

type Option func(*executeOptions)

type executeOptions struct {
	callProxy string
}

func WithCallProxy(address string) Option {
	return func(opts *executeOptions) {
		opts.callProxy = address
	}
}

// GetChainSpecificIndex gets the index of the operation in the context of the given chain.
func (t *TimelockExecutable) GetChainSpecificIndex(index int) int {
	op := t.proposal.Operations[index]
	chainSelector := op.ChainSelector
	chainSpecificIndex := 0
	for i, op := range t.proposal.Operations {
		if op.ChainSelector == chainSelector && i <= index {
			chainSpecificIndex++
		}
	}

	return chainSpecificIndex
}

// Execute executes the operation at the given index.
// Includes an option to set callProxy to execute the calls through a proxy.
// If the callProxy is not set, the calls will be executed directly
// to the timelock.
func (t *TimelockExecutable) Execute(ctx context.Context, index int, opts ...Option) (types.TransactionResult, error) {
	execOpts := &executeOptions{}
	for _, opt := range opts {
		opt(execOpts)
	}

	op := t.proposal.Operations[index]

	// Get target contract
	execAddress := execOpts.callProxy
	if len(execAddress) == 0 {
		execAddress = t.proposal.TimelockAddresses[op.ChainSelector]
	}

	return t.executors[op.ChainSelector].Execute(
		ctx,
		op,
		execAddress,
		t.predecessors[index],
		t.proposal.Salt(),
	)
}

func (t *TimelockExecutable) setPredecessors(ctx context.Context) error {
	if len(t.predecessors) == 0 && len(t.executors) > 0 {
		var err error
		var converters = make(map[types.ChainSelector]sdk.TimelockConverter)
		for chainSelector, metadata := range t.proposal.ChainMetadata {
			converters[chainSelector], err = newTimelockConverter(chainSelector, metadata)
			if err != nil {
				return fmt.Errorf("unable to create converter from executor: %w", err)
			}
		}

		_, t.predecessors, err = t.proposal.Convert(ctx, converters)
		if err != nil {
			return err
		}
	}

	return nil
}
