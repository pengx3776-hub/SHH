package marketplace

import (
 "context"
 "database/sql"
 "errors"
 "strings"
)

// EditProductDraft does not modify stock, which is managed separately.
func EditProductDraft(ctx context.Context, db *sql.DB, id, ownerID string, status MerchantStatus, d CatalogDraft) error {
 if db == nil || strings.TrimSpace(id) == "" { return errors.New("invalid product or database") }
 if err := ValidatePublication(d, ownerID, status); err != nil { return err }
 result, err := db.ExecContext(ctx, `UPDATE marketplace_products SET category_id=$1,title=$2,price_minor=$3
 WHERE id=$4 AND merchant_id=$5 AND status='draft'`, d.CategoryID, strings.TrimSpace(d.Title), d.PriceMinor, id, ownerID)
 return requireProductUpdate(result, err)
}

// PublishProduct requires a trusted, current merchant status from the caller.
// The application must serialize publication with merchant suspension.
func PublishProduct(ctx context.Context, db *sql.DB, id, ownerID string, status MerchantStatus) error {
 if db == nil || strings.TrimSpace(id) == "" || strings.TrimSpace(ownerID) == "" || status != MerchantApproved {
  return errors.New("invalid or unauthorized publication")
 }
 result, err := db.ExecContext(ctx, `UPDATE marketplace_products SET status='published'
 WHERE id=$1 AND merchant_id=$2 AND status='draft'`, id, ownerID)
 return requireProductUpdate(result, err)
}

func requireProductUpdate(result sql.Result, err error) error {
 if err != nil { return err }
 n, err := result.RowsAffected()
 if err != nil { return err }
 if n != 1 { return errors.New("product unavailable or unauthorized") }
 return nil
}
