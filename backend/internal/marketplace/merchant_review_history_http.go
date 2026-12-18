package marketplace

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// MerchantReviewHistoryHandler must be mounted behind verified session middleware.
func MerchantReviewHistoryHandler(db *sql.DB, auth MerchantReviewAuthorizer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		q := r.URL.Query()
		merchantID := strings.TrimSpace(q.Get("merchant_id"))
		var before int64
		limit := 20
		var err error
		if q.Has("before_id") {
			before, err = strconv.ParseInt(q.Get("before_id"), 10, 64)
			if err != nil || before < 0 {
				http.Error(w, "invalid cursor", http.StatusBadRequest)
				return
			}
		}
		if q.Has("limit") {
			limit, err = strconv.Atoi(q.Get("limit"))
			if err != nil || limit < 1 || limit > 100 {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
		}
		if merchantID == "" {
			http.Error(w, "merchant required", http.StatusBadRequest)
			return
		}
		records, err := ListMerchantReviewHistory(r.Context(), db, auth, merchantID, before, limit)
		if err != nil {
			http.Error(w, "history unavailable", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(records)
	})
}
