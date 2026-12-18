package marketplace

import (
 "context"
 "database/sql"
 "errors"
)

// InitMerchantSchema must run before catalog queries that join merchants.
func InitMerchantSchema(ctx context.Context, db *sql.DB) error {
 if db == nil { return errors.New("missing merchant database") }
 _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS marketplace_merchants (
 id TEXT PRIMARY KEY CHECK (length(trim(id)) > 0),
 status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','suspended')),
 shop_name TEXT NOT NULL CHECK (length(trim(shop_name)) BETWEEN 1 AND 80),
 description TEXT NOT NULL DEFAULT '' CHECK (length(description) <= 2000),
 created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
 )`)
 return err
}
