package merchant

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
)

type Handler struct{ DB *sql.DB }

var slugPattern = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")

type applicationRequest struct {
	StoreName     string `json:"store_name"`
	Slug          string `json:"slug"`
	Category      string `json:"category"`
	Description   string `json:"description"`
	PublicContact string `json:"public_contact"`
}

func (h Handler) Apply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	identity, ok := auth.SessionFromContext(r.Context())
	if !ok || identity.AccountID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 12*1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req applicationRequest
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	req.StoreName = strings.TrimSpace(req.StoreName)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	req.Description = strings.TrimSpace(req.Description)
	req.PublicContact = strings.TrimSpace(req.PublicContact)
	if len([]rune(req.StoreName)) < 2 || len([]rune(req.StoreName)) > 80 || !slugPattern.MatchString(req.Slug) || len(req.Slug) > 80 || len([]rune(req.Description)) < 20 || len([]rune(req.Description)) > 4000 || len(req.PublicContact) < 3 || len(req.PublicContact) > 160 {
		http.Error(w, "invalid application fields", http.StatusBadRequest)
		return
	}
	switch req.Category {
	case "software", "development", "design", "technical", "digital_goods", "other":
	default:
		http.Error(w, "invalid category", http.StatusBadRequest)
		return
	}
	result, err := h.DB.ExecContext(r.Context(), `INSERT INTO merchant_profiles(account_id,store_name,slug,category,description,public_contact,status) VALUES($1,$2,$3,$4,$5,$6,'pending') ON CONFLICT(account_id) DO UPDATE SET store_name=EXCLUDED.store_name,slug=EXCLUDED.slug,category=EXCLUDED.category,description=EXCLUDED.description,public_contact=EXCLUDED.public_contact,status='pending',review_note=NULL,reviewed_by=NULL,reviewed_at=NULL,updated_at=now() WHERE merchant_profiles.status IN ('rejected','pending')`, identity.AccountID, req.StoreName, req.Slug, req.Category, req.Description, req.PublicContact)
	if err != nil {
		http.Error(w, "application could not be saved", http.StatusConflict)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "application unavailable", http.StatusInternalServerError)
		return
	}
	if n != 1 {
		http.Error(w, "application status does not allow resubmission", http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "pending"})
}

type profile struct {
	StoreName   string    `json:"store_name"`
	Slug        string    `json:"slug"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h Handler) Mine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", 405)
		return
	}
	identity, ok := auth.SessionFromContext(r.Context())
	if !ok || identity.AccountID == "" {
		http.Error(w, "unauthorized", 401)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", 503)
		return
	}
	var p profile
	err := h.DB.QueryRowContext(r.Context(), `SELECT store_name,slug,category,description,status,created_at FROM merchant_profiles WHERE account_id=$1`, identity.AccountID).Scan(&p.StoreName, &p.Slug, &p.Category, &p.Description, &p.Status, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(p)
}

// ReviewApplication is restricted to accounts explicitly provisioned with
// merchant_reviewer or platform_admin. Wallet authentication alone is not
// sufficient to perform privileged review actions.
func (h Handler) ReviewApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", 405)
		return
	}
	identity, ok := auth.SessionFromContext(r.Context())
	if !ok || identity.AccountID == "" {
		http.Error(w, "unauthorized", 401)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", 503)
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
		http.Error(w, "invalid account id", 400)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req struct {
		Decision string `json:"decision"`
		Note     string `json:"note"`
	}
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", 400)
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	if req.Decision != "approve" && req.Decision != "reject" && req.Decision != "suspend" && req.Decision != "reinstate" {
		http.Error(w, "invalid decision", 400)
		return
	}
	if req.Decision != "approve" && req.Note == "" {
		http.Error(w, "review reason required", 400)
		return
	}
	if len([]rune(req.Note)) > 1000 {
		http.Error(w, "review note too long", 400)
		return
	}
	status, previous := "approved", "pending"
	switch req.Decision {
	case "reject":
		status = "rejected"
	case "suspend":
		status, previous = "suspended", "approved"
	case "reinstate":
		previous = "suspended"
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "application review unavailable", 500)
		return
	}
	defer tx.Rollback()
	var authorized bool
	if err = tx.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM account_roles WHERE account_id=$1::uuid AND (role='platform_admin' OR (role='merchant_reviewer' AND $2 IN ('approve','reject'))))`, identity.AccountID, req.Decision).Scan(&authorized); err != nil || !authorized {
		http.Error(w, "reviewer not authorized", 403)
		return
	}
	result, err := tx.ExecContext(r.Context(), `UPDATE merchant_profiles SET status=$3,review_note=NULLIF($4,''),reviewed_by=$2::uuid,reviewed_at=now(),updated_at=now() WHERE account_id=$1::uuid AND status=$5`, id, identity.AccountID, status, req.Note, previous)
	if err != nil {
		http.Error(w, "application review unavailable", 500)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "application review unavailable", 500)
		return
	}
	if n != 1 {
		http.Error(w, "merchant not found or invalid status transition", 404)
		return
	}
	_, err = tx.ExecContext(r.Context(), `INSERT INTO merchant_review_events(merchant_account_id,reviewer_account_id,previous_status,decision,note) VALUES($1::uuid,$2::uuid,$5,$3,NULLIF($4,''))`, id, identity.AccountID, status, req.Note, previous)
	if err != nil {
		http.Error(w, "review audit unavailable", 500)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "application review unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}
