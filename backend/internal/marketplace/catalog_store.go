package marketplace

import (
 "context"
 "database/sql"
 "errors"
 "strings"
)

// CreateProductDraft persists a validated draft. The caller must obtain
// merchant identity and status from trusted authentication and storage.
func CreateProductDraft(ctx context.Context, db *sql.DB, id, ownerID string, status MerchantStatus, d CatalogDraft) error {
 if db == nil || strings.TrimSpace(id) == "" { return errors.New("invalid product identifier or database") }
 if err := ValidatePublication(d, ownerID, status); err != nil { return err }
 _, err := db.ExecContext(ctx, `INSERT INTO marketplace_products
 (id, merchant_id, category_id, title, price_minor, stock, status)
 VALUES ($1,$2,$3,$4,$5,$6,'draft')`, id, ownerID, d.CategoryID, strings.TrimSpace(d.Title), d.PriceMinor, d.Stock)
 return err
}

// ArchiveProduct hides a listing without deleting its historical identity.
func ArchiveProduct(ctx context.Context, db *sql.DB, id, ownerID string) error {
 if db == nil || strings.TrimSpace(id) == "" || strings.TrimSpace(ownerID) == "" { return errors.New("invalid product or merchant") }
 result, err := db.ExecContext(ctx, `UPDATE marketplace_products SET status='archived'
 WHERE id=$1 AND merchant_id=$2 AND status IN ('draft','published')`, id, ownerID)
 if err != nil { return err }
 n, err := result.RowsAffected()
 if err != nil { return err }
 if n != 1 { return errors.New("product unavailable or unauthorized") }
 return nil
}
