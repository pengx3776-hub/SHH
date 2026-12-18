package chainwatch

import (
	"context"
	"database/sql"
	"encoding/hex"
	"strings"
	"errors"
	"fmt"
	"math"
)

type ScanCursor struct {
	ChainID         int64
	ContractAddress []byte
	NextBlock       uint64
}

func decodeContractAddress(value string) ([]byte, error) {
	value = strings.TrimPrefix(value, "0x")
	if len(value) != 40 {
		return nil, errors.New("contract address must be 20-byte hex")
	}
	address, err := hex.DecodeString(value)
	if err != nil {
		return nil, errors.New("contract address must be 20-byte hex")
	}
	return address, nil
}

// LoadOrCreateCursor binds a chain's durable scan position to one contract.
// A chain cursor cannot silently be reused for a different contract.
func LoadOrCreateCursor(ctx context.Context, db *sql.DB, chainID int64, contractAddress []byte, initialBlock uint64) (ScanCursor, error) {
	if db == nil {
		return ScanCursor{}, errors.New("chain cursor database is nil")
	}
	if chainID <= 0 || len(contractAddress) != 20 || initialBlock > math.MaxInt64 {
		return ScanCursor{}, errors.New("invalid chain cursor identity")
	}
	_, err := db.ExecContext(ctx, `INSERT INTO chain_scan_cursors(chain_id,contract_address,next_block) VALUES($1,$2,$3) ON CONFLICT(chain_id) DO NOTHING`, chainID, contractAddress, int64(initialBlock))
	if err != nil {
		return ScanCursor{}, fmt.Errorf("initialize chain scan cursor: %w", err)
	}
	var cursor ScanCursor
	var nextBlock int64
	err = db.QueryRowContext(ctx, `SELECT chain_id,contract_address,next_block FROM chain_scan_cursors WHERE chain_id=$1`, chainID).
		Scan(&cursor.ChainID, &cursor.ContractAddress, &nextBlock)
	if err != nil {
		return ScanCursor{}, fmt.Errorf("load chain scan cursor: %w", err)
	}
	if cursor.ChainID != chainID || string(cursor.ContractAddress) != string(contractAddress) {
		return ScanCursor{}, errors.New("chain scan cursor contract mismatch")
	}
	if nextBlock < 0 {
		return ScanCursor{}, errors.New("chain scan cursor is negative")
	}
	cursor.NextBlock = uint64(nextBlock)
	return cursor, nil
}

// AdvanceScanCursor is a compare-and-swap update. It prevents two indexer
// workers from overwriting each other's progress or moving the cursor backward.
func AdvanceScanCursor(ctx context.Context, db *sql.DB, cursor ScanCursor, nextBlock uint64) (ScanCursor, error) {
	if db == nil {
		return ScanCursor{}, errors.New("chain cursor database is nil")
	}
	if cursor.ChainID <= 0 || len(cursor.ContractAddress) != 20 || cursor.NextBlock > math.MaxInt64 ||
		nextBlock <= cursor.NextBlock || nextBlock > math.MaxInt64 {
		return ScanCursor{}, errors.New("invalid chain cursor advance")
	}
	result, err := db.ExecContext(ctx, `UPDATE chain_scan_cursors SET next_block=$4,updated_at=now() WHERE chain_id=$1 AND contract_address=$2 AND next_block=$3`,
		cursor.ChainID, cursor.ContractAddress, int64(cursor.NextBlock), int64(nextBlock))
	if err != nil {
		return ScanCursor{}, fmt.Errorf("advance chain scan cursor: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return ScanCursor{}, fmt.Errorf("check chain scan cursor update: %w", err)
	}
	if changed != 1 {
		return ScanCursor{}, errors.New("chain scan cursor was concurrently changed")
	}
	cursor.NextBlock = nextBlock
	return cursor, nil
}

// ScanOnce fetches one bounded, confirmation-safe range, hands the logs to an
// idempotent processor, and advances the durable cursor only after processing
// succeeds. A crash before cursor advancement intentionally causes replay.
func ScanOnce(ctx context.Context, db *sql.DB, rpc RPCClient, cfg ScanConfig, initialBlock uint64, process func(context.Context, []RPCLog) error) (ScanCursor, ScanBatch, error) {
	if process == nil {
		return ScanCursor{}, ScanBatch{}, errors.New("chain log processor is required")
	}
	contractAddress, err := decodeContractAddress(cfg.ContractAddress)
	if err != nil {
		return ScanCursor{}, ScanBatch{}, err
	}
	cursor, err := LoadOrCreateCursor(ctx, db, cfg.ChainID, contractAddress, initialBlock)
	if err != nil {
		return ScanCursor{}, ScanBatch{}, err
	}
	batch, err := rpc.ScanSafeLogs(ctx, cfg, cursor.NextBlock)
	if err != nil {
		return cursor, ScanBatch{}, err
	}
	if batch.FromBlock == 0 && batch.ToBlock == 0 && batch.SafeHead == 0 && cursor.NextBlock > 0 {
		return cursor, batch, nil
	}
	if batch.FromBlock > batch.ToBlock {
		return cursor, batch, nil
	}
	if err := process(ctx, batch.Logs); err != nil {
		return cursor, batch, fmt.Errorf("process chain logs: %w", err)
	}
	if batch.ToBlock == math.MaxUint64 || batch.ToBlock >= math.MaxInt64 {
		return cursor, batch, errors.New("chain scan cursor exceeds supported block range")
	}
	advanced, err := AdvanceScanCursor(ctx, db, cursor, batch.ToBlock+1)
	if err != nil {
		return cursor, batch, err
	}
	return advanced, batch, nil
}
