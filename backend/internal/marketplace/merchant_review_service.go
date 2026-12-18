package marketplace

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// MerchantReviewAuthorizer must resolve the authenticated identity and review
// permission from trusted server-side session and role data, never request JSON.
type MerchantReviewAuthorizer interface {
	AuthorizedMerchantReviewer(ctx context.Context) (reviewerID string, err error)
}

// SubmitMerchantReview is the service entry point for administrative reviews.
// A missing authorizer, failed authorization or empty identity denies access.
func SubmitMerchantReview(ctx context.Context, db *sql.DB, auth MerchantReviewAuthorizer, merchantID, expected, next, reason string) error {
	if auth == nil {
		return errors.New("merchant review access denied")
	}
	reviewerID, err := auth.AuthorizedMerchantReviewer(ctx)
	if err != nil || strings.TrimSpace(reviewerID) == "" {
		return errors.New("merchant review access denied")
	}
	return ReviewMerchantWithAudit(ctx, db, reviewerID, merchantID, expected, next, reason)
}
