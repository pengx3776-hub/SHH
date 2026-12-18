package marketplace

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// TransitionMerchantStatus is a persistence primitive. Callers must authenticate
// and authorize the reviewer and record an audit event in the same transaction.
func TransitionMerchantStatus(ctx context.Context, tx *sql.Tx, merchantID, expected, next string) error {
	if tx == nil || strings.TrimSpace(merchantID) == "" {
		return errors.New("invalid merchant review")
	}
	allowed := (expected == "pending" && (next == "approved" || next == "rejected")) ||
		(expected == "approved" && next == "suspended") ||
		(expected == "suspended" && next == "approved") ||
		(expected == "rejected" && next == "pending")
	if !allowed {
		return errors.New("invalid merchant status transition")
	}
	result, err := tx.ExecContext(ctx, "UPDATE marketplace_merchants SET status=$1 WHERE id=$2 AND status=$3", next, merchantID, expected)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("merchant missing or status changed")
	}
	return nil
}
