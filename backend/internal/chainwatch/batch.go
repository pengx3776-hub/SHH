package chainwatch

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
)

// CommitPaymentBatch accepts only events already verified by a trusted
// contract ABI adapter and canonical block verifier. Empty verified batches
// may advance the cursor as well.
func CommitPaymentBatch(ctx context.Context, db *sql.DB, chainID int64, contract []byte, from, to uint64, events []PaymentLog, confirmations uint64) error {
	if db == nil || chainID <= 0 || len(contract) != 20 || from > to || to >= math.MaxInt64 || confirmations == 0 {
		return errors.New("invalid payment batch")
	}
	for _, event := range events {
		if event.ChainID != chainID || event.BlockNumber < 0 || uint64(event.BlockNumber) < from || uint64(event.BlockNumber) > to {
			return errors.New("payment event outside batch")
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock the cursor before touching orders. A stale worker fails before
	// processing events; rollback also restores the cursor on any failure.
	if err := AdvanceCursor(ctx, tx, chainID, contract, from, to+1); err != nil {
		return err
	}
	for i, event := range events {
		if err := recordFinalizedPaymentTx(ctx, tx, event, confirmations); err != nil {
			return fmt.Errorf("payment batch event %d: %w", i, err)
		}
	}
	return tx.Commit()
}
