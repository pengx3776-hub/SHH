package chainwatch

import (
	"context"
	"database/sql"
	"errors"
)

// ApplyEscrowEvent atomically reserves an already validated testnet event
// and applies its order transition. The callback must use only the supplied
// transaction for database writes and must reject unmatched orders.
func ApplyEscrowEvent(ctx context.Context, db *sql.DB, event EscrowEventIdentity, transition func(context.Context, *sql.Tx) error) (bool, error) {
	if db == nil || transition == nil {
		return false, errors.New("escrow event requires database and order transition")
	}
	if _, err := event.Key(); err != nil {
		return false, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	reserved, err := ReserveEscrowEvent(ctx, tx, event)
	if err != nil || !reserved {
		return false, err
	}
	if err := transition(ctx, tx); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
