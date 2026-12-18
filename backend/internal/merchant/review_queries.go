package merchant

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
)

func (h Handler) requireReviewer(w http.ResponseWriter, r *http.Request) (string, bool) {
	identity, ok := auth.SessionFromContext(r.Context())
	if !ok || identity.AccountID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return "", false
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return "", false
	}
	var allowed bool
	err := h.DB.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM account_roles WHERE account_id=$1::uuid AND role IN ('platform_admin','merchant_reviewer'))`, identity.AccountID).Scan(&allowed)
	if err != nil {
		http.Error(w, "authorization unavailable", http.StatusInternalServerError)
		return "", false
	}
	if !allowed {
		http.Error(w, "forbidden", http.StatusForbidden)
		return "", false
	}
	return identity.AccountID, true
}

func (h Handler) PendingApplications(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := h.requireReviewer(w, r); !ok {
		return
	}
	limit := 25
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = n
	}
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 1000000 {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
		offset = n
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT account_id::text,store_name,slug,category,description,public_contact,created_at FROM merchant_profiles WHERE status='pending' ORDER BY created_at ASC,account_id ASC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type application struct {
		AccountID     string `json:"account_id"`
		StoreName     string `json:"store_name"`
		Slug          string `json:"slug"`
		Category      string `json:"category"`
		Description   string `json:"description"`
		PublicContact string `json:"public_contact"`
		CreatedAt     string `json:"created_at"`
	}
	out := make([]application, 0)
	for rows.Next() {
		var v application
		if err := rows.Scan(&v.AccountID, &v.StoreName, &v.Slug, &v.Category, &v.Description, &v.PublicContact, &v.CreatedAt); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (h Handler) ReviewHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := h.requireReviewer(w, r); !ok {
		return
	}
	id := r.PathValue("account_id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 0 {
			id = parts[len(parts)-1]
		}
	}
	if !uuidRE.MatchString(id) {
		http.Error(w, "invalid account id", http.StatusBadRequest)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT reviewer_account_id::text,decision,note,created_at FROM merchant_review_events WHERE merchant_account_id=$1::uuid ORDER BY created_at DESC,id DESC LIMIT 100`, id)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type event struct {
		ReviewerAccountID string `json:"reviewer_account_id"`
		Decision          string `json:"decision"`
		Note              string `json:"note,omitempty"`
		CreatedAt         string `json:"created_at"`
	}
	out := make([]event, 0)
	for rows.Next() {
		var v event
		if err := rows.Scan(&v.ReviewerAccountID, &v.Decision, &v.Note, &v.CreatedAt); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
