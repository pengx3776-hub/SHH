package merchant

import (
	"database/sql"
	"net/http"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
)

// RegisterRoutes mounts merchant and catalog endpoints on a Go 1.23 ServeMux.
// The caller remains responsible for constructing the mux and wiring it into
// the actual HTTP server. Public catalog reads are intentionally unauthenticated;
// every mutation and every reviewer endpoint is wrapped in wallet session auth.
func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	h := Handler{DB: db}
	protect := func(next http.Handler) http.Handler {
		return auth.SessionMiddleware{DB: db, Next: next}
	}
	mux.Handle("POST /api/merchant/apply", protect(http.HandlerFunc(h.Apply)))
	mux.Handle("GET /api/merchant/me", protect(http.HandlerFunc(h.Mine)))
	mux.Handle("POST /api/merchant/products", protect(http.HandlerFunc(h.CreateProduct)))
	mux.Handle("PUT /api/merchant/products/{id}", protect(http.HandlerFunc(h.UpdateProduct)))
	mux.Handle("PATCH /api/merchant/products/{id}/status", protect(http.HandlerFunc(h.SetProductStatus)))
	mux.Handle("POST /api/admin/products/{id}/review", protect(http.HandlerFunc(h.ReviewProduct)))
	mux.Handle("GET /api/merchant/products/{id}/review-history", protect(http.HandlerFunc(h.ProductReviewHistory)))
	mux.Handle("GET /api/products", http.HandlerFunc(h.ListProducts))
	mux.Handle("GET /api/admin/merchants/pending", protect(http.HandlerFunc(h.PendingApplications)))
	mux.Handle("POST /api/admin/merchants/{account_id}/review", protect(http.HandlerFunc(h.ReviewApplication)))
	mux.Handle("GET /api/admin/merchants/{account_id}/history", protect(http.HandlerFunc(h.ReviewHistory)))
}
