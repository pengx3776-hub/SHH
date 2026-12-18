package order

import (
	"database/sql"
	"net/http"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
)

// RegisterRoutes mounts order endpoints behind the verified wallet-session
// middleware. The authenticated account ID is copied into the order package's
// buyer/seller contexts; clients cannot set either identity themselves.
func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	h := HTTPHandler{DB: db}
	protect := func(next http.Handler) http.Handler {
		bridge := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity, ok := auth.SessionFromContext(r.Context())
			if !ok || identity.AccountID == "" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := WithAuthenticatedBuyer(r.Context(), identity.AccountID)
			ctx = WithAuthenticatedSeller(ctx, identity.AccountID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
		return auth.SessionMiddleware{DB: db, Next: bridge}
	}
	mux.Handle("POST /api/products/{id}/orders", protect(http.HandlerFunc(h.CreateFromProduct)))
	mux.Handle("POST /api/orders", protect(http.HandlerFunc(h.Create)))
	mux.Handle("GET /api/orders", protect(http.HandlerFunc(h.List)))
	mux.Handle("GET /api/seller/orders", protect(http.HandlerFunc(h.ListSeller)))
	mux.Handle("POST /api/orders/{id}/delivery", protect(http.HandlerFunc(h.MarkDelivered)))
	mux.Handle("POST /api/orders/{id}/confirm-receipt", protect(http.HandlerFunc(h.ConfirmReceipt)))
	mux.Handle("GET /api/orders/{id}", protect(http.HandlerFunc(h.Detail)))
	mux.Handle("POST /api/orders/{id}/cancel", protect(http.HandlerFunc(h.Cancel)))
	mux.Handle("GET /api/orders/{id}/disputes", protect(http.HandlerFunc(h.ListDisputes)))
	mux.Handle("POST /api/orders/{id}/disputes", protect(http.HandlerFunc(h.OpenDispute)))
}
