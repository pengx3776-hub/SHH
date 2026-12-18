package marketplace

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type MerchantReviewRecord struct {
	ID int64 `json:"id"`
	MerchantID string `json:"merchant_id"`
	ReviewerID string `json:"reviewer_id"`
	PreviousStatus string `json:"previous_status"`
	NextStatus string `json:"next_status"`
	Reason string `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// ListMerchantReviewHistory returns a bounded page for authorized reviewers.
// beforeID zero starts at the newest record.
func ListMerchantReviewHistory(ctx context.Context, db *sql.DB, auth MerchantReviewAuthorizer, merchantID string, beforeID int64, limit int) ([]MerchantReviewRecord, error) {
	if auth == nil {
		return nil, errors.New("merchant review access denied")
	}
	id, err := auth.AuthorizedMerchantReviewer(ctx)
	if err != nil || strings.TrimSpace(id) == "" {
		return nil, errors.New("merchant review access denied")
	}
	if db == nil || strings.TrimSpace(merchantID) == "" || beforeID < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid merchant history query")
	}
	rows, err := db.QueryContext(ctx, `SELECT id, merchant_id, reviewer_id, previous_status, next_status, reason, created_at
		FROM marketplace_merchant_review_audit
		WHERE merchant_id=$1 AND ($2=0 OR id<$2)
		ORDER BY id DESC LIMIT $3`, merchantID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]MerchantReviewRecord, 0)
	for rows.Next() {
		var record MerchantReviewRecord
		if err := rows.Scan(&record.ID, &record.MerchantID, &record.ReviewerID, &record.PreviousStatus, &record.NextStatus, &record.Reason, &record.CreatedAt); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return records, nil
}
