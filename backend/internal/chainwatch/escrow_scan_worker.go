package chainwatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// EscrowScanWorker coordinates a single confirmed scan batch.
// Process must return nil only after durable, idempotent order funding
// (including recognition of an already committed identical event).
type EscrowScanWorker struct {
	RPC EscrowScanRPC
	Cursor EscrowScanCursor
	Contract common.Address
	Topic common.Hash
	InitialBlock uint64
	MinimumConfirmations uint64
	Process func(context.Context, types.Log) error
}

// RunBatch leaves the checkpoint unchanged on processing failure.
// A retry may replay earlier events; Process must be idempotent.
func (w EscrowScanWorker) RunBatch(ctx context.Context) (int, error) {
	if w.Process == nil || w.RPC == nil || w.MinimumConfirmations == 0 {
		return 0, errors.New("invalid escrow worker configuration")
	}
	start, err := w.Cursor.Load(ctx, w.Contract, w.Topic, w.InitialBlock)
	if err != nil {
		return 0, fmt.Errorf("load escrow checkpoint: %w", err)
	}
	logs, next, err := ScanConfirmedEscrowLogs(ctx, w.RPC, w.Contract, w.Topic, start, w.MinimumConfirmations)
	if err != nil {
		return 0, fmt.Errorf("scan escrow events: %w", err)
	}
	if next == start {
		return 0, nil
	}
	for i, event := range logs {
		if err := ctx.Err(); err != nil {
			return i, err
		}
		if err := w.Process(ctx, event); err != nil {
			return i, fmt.Errorf("process escrow event: %w", err)
		}
	}
	if err := w.Cursor.Advance(ctx, w.Contract, w.Topic, start, next); err != nil {
		return len(logs), fmt.Errorf("advance escrow checkpoint: %w", err)
	}
	return len(logs), nil
}
