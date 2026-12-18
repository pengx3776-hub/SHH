package chainwatch

import (
	"context"
	"database/sql"
	"errors"
)

// InitializeEscrowEventSchema applies the additive reservation schema.
// Call explicitly during testnet deployment, before starting event workers.
// This does not migrate orders or enable payment processing.
func InitializeEscrowEventSchema(ctx context.Context, db *sql.DB, chainID uint64) error {
	if db == nil || chainID != 97 {
		return errors.New("escrow schema requires a testnet database")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, EscrowEventSchema); err != nil {
		return err
	}
	return tx.Commit()
}
