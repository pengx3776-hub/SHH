package merchant

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
)

// ReviewProduct permits only platform administrators to review submitted listings.
func (h Handler) ReviewProduct(w http.ResponseWriter, r *http.Request) {
	identity, ok := auth.SessionFromContext(r.Context())
	if !ok || identity.AccountID == "" {
		http.Error(w, "unauthorized", 401)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", 503)
		return
	}
	id := r.PathValue("id")
	if !uuidRE.MatchString(id) {
		http.Error(w, "invalid product id", 400)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	defer r.Body.Close()
	var req struct {
		Decision string `json:"decision"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		http.Error(w, "invalid request", 400)
		return
	}
	var status string
	switch req.Decision {
	case "approve":
		status = "active"
	case "reject":
		status = "rejected"
	default:
		http.Error(w, "invalid decision", 400)
		return
	}
	result, err := h.DB.ExecContext(r.Context(), `UPDATE products SET status=$2,updated_at=now() WHERE id=$1::uuid AND status='pending_review' AND EXISTS (SELECT 1 FROM account_roles WHERE account_id=$3::uuid AND role='platform_admin') AND EXISTS (SELECT 1 FROM merchant_profiles WHERE account_id=products.merchant_account_id AND status='approved')`, id, status, identity.AccountID)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	if n != 1 {
		http.Error(w, "review not permitted or listing unavailable", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}
