package merchant

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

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
		Note string `json:"note"`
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
	req.Note = strings.TrimSpace(req.Note)
	if len([]rune(req.Note)) > 1000 || (req.Decision == "reject" && req.Note == "") {
		http.Error(w, "invalid review note", 400)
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
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), `UPDATE products SET status=$2,updated_at=now() WHERE id=$1::uuid AND status='pending_review' AND EXISTS (SELECT 1 FROM account_roles WHERE account_id=$3::uuid AND role='platform_admin') AND EXISTS (SELECT 1 FROM merchant_profiles WHERE account_id=products.merchant_account_id AND status='approved')`, id, status, identity.AccountID)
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
	if _, err := tx.ExecContext(r.Context(), `INSERT INTO product_review_events(product_id,reviewer_id,decision,note) VALUES($1::uuid,$2::uuid,$3,$4)`, id, identity.AccountID, req.Decision, req.Note); err != nil {
		http.Error(w, "review audit unavailable", 500)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}

func (h Handler) ProductReviewHistory(w http.ResponseWriter, r *http.Request) {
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
	var allowed bool
	err := h.DB.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM products WHERE id=$1::uuid AND (merchant_account_id=$2::uuid OR EXISTS (SELECT 1 FROM account_roles WHERE account_id=$2::uuid AND role='platform_admin')))`, id, identity.AccountID).Scan(&allowed)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	if !allowed {
		http.NotFound(w, r)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT decision,note,created_at::text FROM product_review_events WHERE product_id=$1::uuid ORDER BY id DESC LIMIT 100`, id)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	defer rows.Close()
	type event struct {
		Decision string `json:"decision"`
		Note string `json:"note"`
		CreatedAt string `json:"created_at"`
	}
	out := make([]event, 0)
	for rows.Next() {
		var e event
		if err := rows.Scan(&e.Decision, &e.Note, &e.CreatedAt); err != nil {
			http.Error(w, "database error", 500)
			return
		}
		out = append(out, e)
	}
	if rows.Err() != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
