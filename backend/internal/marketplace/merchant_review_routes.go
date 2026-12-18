package marketplace

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

// RegisterMerchantReviewRoutes initializes storage and mounts the review module.
// identity must resolve verified sessions on each request. The caller must
// supply a dedicated administrative mux and protect its transport.
func RegisterMerchantReviewRoutes(ctx context.Context, mux *http.ServeMux, db *sql.DB, identity MerchantReviewIdentityResolver) error {
	if mux == nil || db == nil || identity == nil {
		return errors.New("merchant review routes: missing dependencies")
	}
	if err := InitMerchantReviewModule(ctx, db); err != nil {
		return err
	}
	auth := DatabaseMerchantReviewAuthorizer{DB: db, Identity: identity}
	mux.Handle("/api/admin/merchants/review", MerchantReviewHandler(db, auth))
	mux.Handle("/api/admin/merchants/review/history", MerchantReviewHistoryHandler(db, auth))
	return nil
}
