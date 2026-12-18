package merchant

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
)

var uuidRE = regexp.MustCompile("^[0-9a-fA-F-]{36}$")

type productRequest struct {
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	Description    string `json:"description"`
	Category       string `json:"category"`
	DeliveryType   string `json:"delivery_type"`
	DeliveryTerms  string `json:"delivery_terms"`
	ChainID        int64  `json:"chain_id"`
	TokenAddress   string `json:"token_address"`
	PriceBaseUnits string `json:"price_base_units"`
}

func (h Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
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
	r.Body = http.MaxBytesReader(w, r.Body, 24*1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var p productRequest
	if err := dec.Decode(&p); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", 400)
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Slug = strings.ToLower(strings.TrimSpace(p.Slug))
	p.Description = strings.TrimSpace(p.Description)
	p.DeliveryTerms = strings.TrimSpace(p.DeliveryTerms)
	p.TokenAddress = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(p.TokenAddress)), "0x")
	if len([]rune(p.Name)) < 2 || len([]rune(p.Name)) > 160 || !slugPattern.MatchString(p.Slug) || len(p.Slug) > 160 || len([]rune(p.Description)) < 20 || len([]rune(p.Description)) > 10000 || len([]rune(p.DeliveryTerms)) < 10 || len([]rune(p.DeliveryTerms)) > 4000 || p.ChainID <= 0 || len(p.TokenAddress) != 40 {
		http.Error(w, "invalid product fields", 400)
		return
	}
	for _, c := range p.TokenAddress {
		if !strings.ContainsRune("0123456789abcdef", c) {
			http.Error(w, "invalid token address", 400)
			return
		}
	}
	if !regexp.MustCompile("^[1-9][0-9]{0,77}$").MatchString(p.PriceBaseUnits) {
		http.Error(w, "invalid price", 400)
		return
	}
	switch p.Category {
	case "electronics", "virtual_goods", "software", "development_services", "design_services", "other":
	default:
		http.Error(w, "invalid category", 400)
		return
	}
	switch p.DeliveryType {
	case "digital", "service", "physical":
	default:
		http.Error(w, "invalid delivery type", 400)
		return
	}
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		http.Error(w, "id generation failed", 500)
		return
	}
	id := hex.EncodeToString(b[:])
	productID := id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
	token, _ := hex.DecodeString(p.TokenAddress)
	var status string
	err := h.DB.QueryRowContext(r.Context(), `INSERT INTO products(id,merchant_account_id,name,slug,description,category,delivery_type,delivery_terms,chain_id,token_address,price_base_units,status)
SELECT $1::uuid,$2::uuid,$3,$4,$5,$6,$7,$8,$9,$10,$11::numeric,'draft'
WHERE EXISTS (SELECT 1 FROM merchant_profiles WHERE account_id=$2::uuid AND status='approved')
RETURNING status`, productID, identity.AccountID, p.Name, p.Slug, p.Description, p.Category, p.DeliveryType, p.DeliveryTerms, p.ChainID, token, p.PriceBaseUnits).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "approved merchant profile required", 403)
		return
	}
	if err != nil {
		http.Error(w, "product could not be created", 409)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"id": productID, "status": status})
}

func (h Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", 405)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", 503)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT id::text,name,slug,description,category,delivery_type,delivery_terms,chain_id,'0x'||encode(token_address,'hex'),price_base_units::text,status,created_at::text FROM products WHERE status='active' ORDER BY created_at DESC,id DESC LIMIT 100`)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	defer rows.Close()
	type item struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Slug           string `json:"slug"`
		Description    string `json:"description"`
		Category       string `json:"category"`
		DeliveryType   string `json:"delivery_type"`
		DeliveryTerms  string `json:"delivery_terms"`
		ChainID        int64  `json:"chain_id"`
		TokenAddress   string `json:"token_address"`
		PriceBaseUnits string `json:"price_base_units"`
		Status         string `json:"status"`
		CreatedAt      string `json:"created_at"`
	}
	out := make([]item, 0)
	for rows.Next() {
		var v item
		if err := rows.Scan(&v.ID, &v.Name, &v.Slug, &v.Description, &v.Category, &v.DeliveryType, &v.DeliveryTerms, &v.ChainID, &v.TokenAddress, &v.PriceBaseUnits, &v.Status, &v.CreatedAt); err != nil {
			http.Error(w, "database error", 500)
			return
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
