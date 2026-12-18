package marketplace

import (
 "context"
 "database/sql"
 "errors"
)

// ReserveApprovedMerchantInventory must run in the same transaction as order
// creation. Merchant suspension must update the same merchant row.
func ReserveApprovedMerchantInventory(ctx context.Context, tx *sql.Tx, productID, merchantID string, quantity int64) error {
 if tx == nil || productID == "" || merchantID == "" || quantity <= 0 {
  return errors.New("invalid reservation")
 }
 var status string
 if err := tx.QueryRowContext(ctx, "SELECT status FROM marketplace_merchants WHERE id=$1 FOR UPDATE", merchantID).Scan(&status); err != nil {
  return err
 }
 if status != "approved" { return errors.New("merchant not approved") }
 return ReserveInventory(ctx, tx, productID, merchantID, quantity)
}
