package marketplace

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// InitMerchantReviewPermissionSchema creates an explicit reviewer allowlist.
// Grants must be provisioned by a separately authorized administrative process.
func InitMerchantReviewPermissionSchema(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return errors.New("missing permission database")
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS marketplace_merchant_review_permissions (
		reviewer_id TEXT PRIMARY KEY CHECK (length(trim(reviewer_id)) > 0),
		enabled BOOLEAN NOT NULL DEFAULT FALSE
	)`)
	return err
}

// MerchantReviewIdentityResolver must resolve a verified server-side session
// to a stable account identifier, not an identifier supplied by the client.
type MerchantReviewIdentityResolver interface {
	AuthenticatedMerchantReviewIdentity(context.Context) (string, error)
}

type DatabaseMerchantReviewAuthorizer struct {
	DB *sql.DB
	Identity MerchantReviewIdentityResolver
}

func (a DatabaseMerchantReviewAuthorizer) AuthorizedMerchantReviewer(ctx context.Context) (string, error) {
	denied := errors.New("merchant review access denied")
	if a.DB == nil || a.Identity == nil {
		return "", denied
	}
	id, err := a.Identity.AuthenticatedMerchantReviewIdentity(ctx)
	if err != nil || strings.TrimSpace(id) == "" {
		return "", denied
	}
	var enabled bool
	err = a.DB.QueryRowContext(ctx, "SELECT enabled FROM marketplace_merchant_review_permissions WHERE reviewer_id=$1", id).Scan(&enabled)
	if err != nil || !enabled {
		return "", denied
	}
	return id, nil
}
