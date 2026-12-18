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

var uuidRE = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$")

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
	StockAvailable *int64 `json:"stock_available"`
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
	if p.StockAvailable != nil && *p.StockAvailable < 0 {
		http.Error(w, "invalid stock", 400)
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
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	id := hex.EncodeToString(b[:])
	productID := id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
	token, _ := hex.DecodeString(p.TokenAddress)
	var status string
	err := h.DB.QueryRowContext(r.Context(), `INSERT INTO products(id,merchant_account_id,name,slug,description,category,delivery_type,delivery_terms,chain_id,token_address,price_base_units,status,stock_available)
SELECT $1::uuid,$2::uuid,$3,$4,$5,$6,$7,$8,$9,$10,$11::numeric,'draft',$12
WHERE EXISTS (SELECT 1 FROM merchant_profiles WHERE account_id=$2::uuid AND status='approved')
RETURNING status`, productID, identity.AccountID, p.Name, p.Slug, p.Description, p.Category, p.DeliveryType, p.DeliveryTerms, p.ChainID, token, p.PriceBaseUnits,p.StockAvailable).Scan(&status)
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
	rows, err := h.DB.QueryContext(r.Context(), `SELECT id::text,name,slug,description,category,delivery_type,delivery_terms,chain_id,'0x'||encode(token_address,'hex'),price_base_units::text,status,created_at::text,stock_available FROM products WHERE status='active' AND EXISTS (SELECT 1 FROM merchant_profiles m WHERE m.account_id=products.merchant_account_id AND m.status='approved') ORDER BY created_at DESC,id DESC LIMIT 100`)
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
		StockAvailable *int64 `json:"stock_available"`
	}
	out := make([]item, 0)
	for rows.Next() {
		var v item
		if err := rows.Scan(&v.ID, &v.Name, &v.Slug, &v.Description, &v.Category, &v.DeliveryType, &v.DeliveryTerms, &v.ChainID, &v.TokenAddress, &v.PriceBaseUnits, &v.Status, &v.CreatedAt, &v.StockAvailable); err != nil {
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

// UpdateProduct replaces editable listing fields for a product owned by the
// authenticated, approved merchant. Product state is managed separately.
func (h Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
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
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 0 {
			id = parts[len(parts)-1]
		}
	}
	if !uuidRE.MatchString(id) {
		http.Error(w, "invalid product id", 400)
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
	if p.StockAvailable != nil && *p.StockAvailable < 0 {
		http.Error(w, "invalid stock", 400)
		return
	}
	switch p.DeliveryType {
	case "digital", "service", "physical":
	default:
		http.Error(w, "invalid delivery type", 400)
		return
	}
	token, _ := hex.DecodeString(p.TokenAddress)
	result, err := h.DB.ExecContext(r.Context(), `UPDATE products SET name=$3,slug=$4,description=$5,category=$6,delivery_type=$7,delivery_terms=$8,chain_id=$9,token_address=$10,price_base_units=$11::numeric,stock_available=COALESCE($12,stock_available),updated_at=now() WHERE id=$1::uuid AND merchant_account_id=$2::uuid AND EXISTS (SELECT 1 FROM merchant_profiles WHERE account_id=$2::uuid AND status='approved') AND status IN ('draft','paused','rejected')`, id, identity.AccountID, p.Name, p.Slug, p.Description, p.Category, p.DeliveryType, p.DeliveryTerms, p.ChainID, token, p.PriceBaseUnits,p.StockAvailable)
	if err != nil {
		http.Error(w, "product could not be updated", 409)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	if n != 1 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// SetProductStatus allows a merchant to pause a listing or submit a draft for
// review. Activation remains an explicit platform-review operation.
func (h Handler) SetProductStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		w.Header().Set("Allow", http.MethodPatch)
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
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 0 {
			id = parts[len(parts)-1]
		}
	}
	if !uuidRE.MatchString(id) {
		http.Error(w, "invalid product id", 400)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req struct {
		Status string `json:"status"`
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
	if req.Status != "paused" && req.Status != "pending_review" {
		http.Error(w, "status transition not allowed", 400)
		return
	}
	result, err := h.DB.ExecContext(r.Context(), `UPDATE products SET status=$3,updated_at=now() WHERE id=$1::uuid AND merchant_account_id=$2::uuid AND EXISTS (SELECT 1 FROM merchant_profiles WHERE account_id=$2::uuid AND status='approved') AND (($3='paused' AND status IN ('active','pending_review','draft')) OR ($3='pending_review' AND status IN ('draft','rejected','paused')))`, id, identity.AccountID, req.Status)
	if err != nil {
		http.Error(w, "product status could not be changed", 409)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}
	if n != 1 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": req.Status})
}
