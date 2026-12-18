package chainwatch

import (
	"context"
	"database/sql"
	"errors"
)

// EscrowEventSchema is an additive PostgreSQL schema for testnet event
// reservations. Apply through the deployment migration process before use.
const EscrowEventSchema = `
CREATE TABLE IF NOT EXISTS escrow_testnet_event_reservations (
    event_key TEXT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

// ReserveEscrowEvent reserves an event inside the caller's transaction.
// The caller must apply the validated order transition in that same
// transaction and roll back on failure. A reservation alone is not payment.
func ReserveEscrowEvent(ctx context.Context, tx *sql.Tx, event EscrowEventIdentity) (bool, error) {
	if tx == nil {
		return false, errors.New("escrow event requires a transaction")
	}
	key, err := event.Key()
	if err != nil {
		return false, err
	}
	result, err := tx.ExecContext(ctx, `
INSERT INTO escrow_testnet_event_reservations (event_key)
VALUES ($1) ON CONFLICT (event_key) DO NOTHING`, key)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if n != 0 && n != 1 {
		return false, errors.New("unexpected escrow reservation row count")
	}
	return n == 1, nil
}
