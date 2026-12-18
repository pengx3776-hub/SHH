package chainwatch

import (
	"context"
	"database/sql"
	"errors"
)

// EscrowFundingOrders adapts the existing order store. Implementations must
// lock the order while loading terms and conditionally mark only unpaid orders
// as funded, using the supplied transaction for both operations.
type EscrowFundingOrders interface {
	LockPendingFunding(context.Context, *sql.Tx, [16]byte) (ExpectedEscrowFunding, error)
	MarkEscrowFunded(context.Context, *sql.Tx, [16]byte, string) error
}

// ApplyConfirmedEscrowFunding coordinates trusted RPC evidence and order
// storage. The RPC adapter must bind funding to the exact verified log index
// and configured escrow contract before calling this function.
func ApplyConfirmedEscrowFunding(ctx context.Context, db *sql.DB, orders EscrowFundingOrders, funding EscrowFunding, identity EscrowEventIdentity, confirmation EscrowConfirmation, minimum uint64) (bool, error) {
	if orders == nil {
		return false, errors.New("missing escrow order store")
	}
	if identity.ChainID != confirmation.ChainID || identity.TransactionHash != confirmation.TransactionHash {
		return false, errors.New("escrow confirmation identity mismatch")
	}
	if err := VerifyEscrowConfirmation(confirmation, minimum); err != nil {
		return false, err
	}
	key, err := identity.Key()
	if err != nil {
		return false, err
	}
	return ApplyEscrowEvent(ctx, db, identity, func(ctx context.Context, tx *sql.Tx) error {
		expected, err := orders.LockPendingFunding(ctx, tx, funding.OrderID)
		if err != nil {
			return err
		}
		if err := MatchEscrowFunding(funding, expected); err != nil {
			return err
		}
		return orders.MarkEscrowFunded(ctx, tx, funding.OrderID, key)
	})
}
