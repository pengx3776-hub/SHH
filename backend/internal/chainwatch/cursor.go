package chainwatch

import (
	"context"
	"database/sql"
	"errors"
	"math"
)

var ErrCursorConflict = errors.New("scan cursor changed or contract mismatch")

// LoadOrCreateCursor preserves the original starting height on restart.
// The current schema permits one escrow contract per chain.
func LoadOrCreateCursor(ctx context.Context, db *sql.DB, chainID int64, contract []byte, start uint64) (uint64, error) {
	if db == nil || chainID <= 0 || len(contract) != 20 || start > math.MaxInt64 {
		return 0, errors.New("invalid scan cursor configuration")
	}
	_, err := db.ExecContext(ctx, `INSERT INTO chain_scan_cursors (chain_id, contract_address, next_block)
		VALUES ($1,$2,$3) ON CONFLICT (chain_id) DO NOTHING`, chainID, contract, int64(start))
	if err != nil {
		return 0, err
	}
	var next int64
	err = db.QueryRowContext(ctx, `SELECT next_block FROM chain_scan_cursors
		WHERE chain_id=$1 AND contract_address=$2`, chainID, contract).Scan(&next)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCursorConflict
	}
	if err != nil {
		return 0, err
	}
	if next < 0 {
		return 0, errors.New("negative scan cursor")
	}
	return uint64(next), nil
}

// AdvanceCursor must run in the same transaction as successful event processing.
// A conflicting worker must roll back its transaction.
func AdvanceCursor(ctx context.Context, tx *sql.Tx, chainID int64, contract []byte, expected, next uint64) error {
	if tx == nil || chainID <= 0 || len(contract) != 20 || next <= expected || next > math.MaxInt64 {
		return errors.New("invalid scan cursor advancement")
	}
	result, err := tx.ExecContext(ctx, `UPDATE chain_scan_cursors SET next_block=$1, updated_at=now()
		WHERE chain_id=$2 AND contract_address=$3 AND next_block=$4`, int64(next), chainID, contract, int64(expected))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrCursorConflict
	}
	return nil
}
