package marketplace

import (
	"context"
	"database/sql"
	"errors"
)

// InitCatalogSchema creates the initial catalog schema in a transaction.
// Invoke through the application's migration runner before serving requests.
func InitCatalogSchema(ctx context.Context, db *sql.DB) error {
	if db == nil { return errors.New("missing catalog database") }
	tx, err := db.BeginTx(ctx, nil)
	if err != nil { return err }
	defer tx.Rollback()
	statements := []string{
		`CREATE TABLE IF NOT EXISTS marketplace_categories (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL CHECK (length(trim(name)) > 0)
		)`,
		`CREATE TABLE IF NOT EXISTS marketplace_products (
			id TEXT PRIMARY KEY,
			merchant_id TEXT NOT NULL CHECK (length(trim(merchant_id)) > 0),
			category_id TEXT NOT NULL REFERENCES marketplace_categories(id),
			title TEXT NOT NULL CHECK (length(trim(title)) BETWEEN 1 AND 120),
			price_minor BIGINT NOT NULL CHECK (price_minor > 0),
			stock BIGINT NOT NULL CHECK (stock >= 0),
			status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','archived'))
		)`,
		`CREATE INDEX IF NOT EXISTS marketplace_products_category_status_idx
			ON marketplace_products(category_id, status, id)`,
		`CREATE INDEX IF NOT EXISTS marketplace_products_merchant_idx
			ON marketplace_products(merchant_id, id)`,
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil { return err }
	}
	return tx.Commit()
}
