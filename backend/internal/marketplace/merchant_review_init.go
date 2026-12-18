package marketplace

import (
	"context"
	"database/sql"
	"fmt"
)

// InitMerchantReviewModule initializes the dependent tables in order.
// The application must call this during startup before mounting review routes.
func InitMerchantReviewModule(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("merchant review: missing database")
	}
	if err := InitMerchantSchema(ctx, db); err != nil {
		return fmt.Errorf("merchant schema: %w", err)
	}
	if err := InitMerchantReviewAuditSchema(ctx, db); err != nil {
		return fmt.Errorf("merchant review audit schema: %w", err)
	}
	if err := InitMerchantReviewPermissionSchema(ctx, db); err != nil {
		return fmt.Errorf("merchant review permission schema: %w", err)
	}
	_, err := db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS merchant_review_audit_merchant_id_idx ON marketplace_merchant_review_audit (merchant_id, id DESC)")
	if err != nil {
		return fmt.Errorf("merchant review history index: %w", err)
	}
	return nil
}
