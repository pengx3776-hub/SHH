package marketplace

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
)

// MerchantReviewHandler requires a server-side session identity resolver.
// Mount only on an authenticated administrative route.
func MerchantReviewHandler(db *sql.DB, auth MerchantReviewAuthorizer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if auth == nil {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}
		var req struct {
			MerchantID string `json:"merchant_id"`
			Expected string `json:"expected_status"`
			Next string `json:"next_status"`
			Reason string `json:"reason"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if err := dec.Decode(new(interface{})); err != io.EOF {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if err := SubmitMerchantReview(r.Context(), db, auth, req.MerchantID, req.Expected, req.Next, req.Reason); err != nil {
			// Do not expose internal database errors or merchant state.
			http.Error(w, "review rejected", http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
