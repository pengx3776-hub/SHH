package marketplace

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// InitMerchantReviewAuditSchema requires InitMerchantSchema to run first.
func InitMerchantReviewAuditSchema(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return errors.New("missing merchant database")
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS marketplace_merchant_review_audit (
		id BIGSERIAL PRIMARY KEY,
		merchant_id TEXT NOT NULL REFERENCES marketplace_merchants(id),
		reviewer_id TEXT NOT NULL CHECK (length(trim(reviewer_id)) > 0),
		previous_status TEXT NOT NULL,
		next_status TEXT NOT NULL,
		reason TEXT NOT NULL CHECK (length(trim(reason)) BETWEEN 1 AND 2000),
		created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

// ReviewMerchantWithAudit must only be called after server-side reviewer
// authorization. reviewerID must come from the authenticated identity.
func ReviewMerchantWithAudit(ctx context.Context, db *sql.DB, reviewerID, merchantID, expected, next, reason string) error {
	reason = strings.TrimSpace(reason)
	if db == nil || strings.TrimSpace(reviewerID) == "" || reason == "" || len([]rune(reason)) > 2000 {
		return errors.New("invalid merchant audit request")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := TransitionMerchantStatus(ctx, tx, merchantID, expected, next); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO marketplace_merchant_review_audit
		(merchant_id, reviewer_id, previous_status, next_status, reason)
		VALUES ($1,$2,$3,$4,$5)`, merchantID, reviewerID, expected, next, reason)
	if err != nil {
		return err
	}
	return tx.Commit()
}
