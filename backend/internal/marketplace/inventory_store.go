package marketplace

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// ReserveInventory must be called in the same transaction as creation of
// a unique order or reservation. The caller must roll back on any error.
// The catalog migration must provide the marketplace_products table.
func ReserveInventory(ctx context.Context, tx *sql.Tx, productID, merchantID string, quantity int64) error {
	if tx == nil || strings.TrimSpace(productID) == "" || strings.TrimSpace(merchantID) == "" || quantity <= 0 {
		return errors.New("invalid inventory reservation")
	}
	result, err := tx.ExecContext(ctx, `UPDATE marketplace_products
SET stock = stock - $1
WHERE id = $2 AND merchant_id = $3 AND status = 'published' AND stock >= $1`, quantity, productID, merchantID)
	if err != nil { return err }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n != 1 { return errors.New("product unavailable or insufficient stock") }
	return nil
}
