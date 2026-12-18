package order

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type buyerContextKey struct{}

// WithAuthenticatedBuyer is intended for trusted authentication middleware only.
// Never populate this context value from request body or query parameters.
func WithAuthenticatedBuyer(ctx context.Context, buyerID string) context.Context {
	return context.WithValue(ctx, buyerContextKey{}, buyerID)
}

type HTTPHandler struct{ DB *sql.DB }

type createOrderRequest struct {
	ID           string `json:"id"`
	SellerID     string `json:"seller_id"`
	TokenAddress string `json:"token_address"`
	Amount       string `json:"amount"`
	ChainID      int64  `json:"chain_id"`
}

type orderListItem struct {
	ID           string `json:"id"`
	SellerID     string `json:"seller_id"`
	ChainID      int64  `json:"chain_id"`
	TokenAddress string `json:"token_address"`
	Amount       string `json:"amount"`
	State        string `json:"state"`
	CreatedAt    string `json:"created_at"`
	Quantity int64 `json:"quantity"`
	ProductID *string `json:"product_id"`
}

func authenticatedBuyer(r *http.Request) (string, bool) {
	buyerID, ok := r.Context().Value(buyerContextKey{}).(string)
	return buyerID, ok && uuidPattern.MatchString(buyerID)
}

func (h HTTPHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	buyerID, ok := authenticatedBuyer(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req createOrderRequest
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if strings.HasPrefix(req.TokenAddress, "0x") {
		req.TokenAddress = req.TokenAddress[2:]
	}
	err := Create(r.Context(), h.DB, buyerID, CreateInput{ID: req.ID, SellerID: req.SellerID, TokenHex: req.TokenAddress, Amount: req.Amount, ChainID: req.ChainID})
	if err != nil {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, _ = io.WriteString(w, `{"status":"created"}`)
}

// List returns only the authenticated buyer's orders. Pagination is bounded
// to avoid unbounded database reads and response sizes.
func (h HTTPHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	buyerID, ok := authenticatedBuyer(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	limit := 50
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
		if err != nil || n < 0 || n > 100000 {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
		offset = n
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT id::text,seller_id::text,chain_id,encode(token_address,'hex'),amount::text,state,created_at::text,quantity,product_id::text FROM orders WHERE buyer_id=$1 ORDER BY created_at DESC,id DESC LIMIT $2 OFFSET $3`, buyerID, limit, offset)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items := make([]orderListItem, 0)
	for rows.Next() {
		var item orderListItem
		if err := rows.Scan(&item.ID, &item.SellerID, &item.ChainID, &item.TokenAddress, &item.Amount, &item.State, &item.CreatedAt, &item.Quantity, &item.ProductID); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		item.TokenAddress = "0x" + strings.ToLower(item.TokenAddress)
		if _, err := hex.DecodeString(strings.TrimPrefix(item.TokenAddress, "0x")); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

type sellerContextKey struct{}

// WithAuthenticatedSeller is intended for trusted authentication middleware only.
func WithAuthenticatedSeller(ctx context.Context, sellerID string) context.Context {
	return context.WithValue(ctx, sellerContextKey{}, sellerID)
}

func authenticatedSeller(r *http.Request) (string, bool) {
	sellerID, ok := r.Context().Value(sellerContextKey{}).(string)
	return sellerID, ok && uuidPattern.MatchString(sellerID)
}

// ListSeller returns only orders assigned to the authenticated seller.
func (h HTTPHandler) ListSeller(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sellerID, ok := authenticatedSeller(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	limit := 50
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
		if err != nil || n < 0 || n > 100000 {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
		offset = n
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT id::text,buyer_id::text,chain_id,encode(token_address,'hex'),amount::text,state,created_at::text,quantity,product_id::text FROM orders WHERE seller_id=$1 ORDER BY created_at DESC,id DESC LIMIT $2 OFFSET $3`, sellerID, limit, offset)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type sellerOrderItem struct {
		ID           string `json:"id"`
		BuyerID      string `json:"buyer_id"`
		ChainID      int64  `json:"chain_id"`
		TokenAddress string `json:"token_address"`
		Amount       string `json:"amount"`
		State        string `json:"state"`
		CreatedAt    string `json:"created_at"`
	Quantity int64 `json:"quantity"`
	ProductID *string `json:"product_id"`
	}
	items := make([]sellerOrderItem, 0)
	for rows.Next() {
		var item sellerOrderItem
		if err := rows.Scan(&item.ID, &item.BuyerID, &item.ChainID, &item.TokenAddress, &item.Amount, &item.State, &item.CreatedAt, &item.Quantity, &item.ProductID); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		item.TokenAddress = "0x" + strings.ToLower(item.TokenAddress)
		if _, err := hex.DecodeString(strings.TrimPrefix(item.TokenAddress, "0x")); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

type orderDetailItem struct {
	ID           string `json:"id"`
	BuyerID      string `json:"buyer_id"`
	SellerID     string `json:"seller_id"`
	ChainID      int64  `json:"chain_id"`
	TokenAddress string `json:"token_address"`
	Amount       string `json:"amount"`
	State        string `json:"state"`
	CreatedAt    string `json:"created_at"`
	Quantity int64 `json:"quantity"`
	ProductID *string `json:"product_id"`
}

// Detail exposes an order only to its authenticated buyer or seller.
// The router should mount this handler at GET /orders/{id}.
func (h HTTPHandler) Detail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actorID, ok := authenticatedBuyer(r)
	if !ok {
		actorID, ok = authenticatedSeller(r)
	}
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 1 {
			id = parts[len(parts)-1]
		}
	}
	if !uuidPattern.MatchString(id) {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}
	var item orderDetailItem
	err := h.DB.QueryRowContext(r.Context(), `SELECT id::text,buyer_id::text,seller_id::text,chain_id,encode(token_address,'hex'),amount::text,state,created_at::text,quantity,product_id::text FROM orders WHERE id=$1 AND (buyer_id=$2 OR seller_id=$2)`, id, actorID).
		Scan(&item.ID, &item.BuyerID, &item.SellerID, &item.ChainID, &item.TokenAddress, &item.Amount, &item.State, &item.CreatedAt, &item.Quantity, &item.ProductID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	item.TokenAddress = "0x" + strings.ToLower(item.TokenAddress)
	if _, err := hex.DecodeString(strings.TrimPrefix(item.TokenAddress, "0x")); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

// Cancel permits the authenticated buyer to cancel an order that is still
// in the created state and has no indexed chain events. The production
// payment flow must additionally prevent cancellation while a payment
// session is active or chain indexing is delayed.
func (h HTTPHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	buyerID, ok := authenticatedBuyer(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 1 {
			id = parts[len(parts)-2]
		}
	}
	if !uuidPattern.MatchString(id) {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()
	var state string
	err = tx.QueryRowContext(r.Context(), `SELECT state FROM orders WHERE id=$1 AND buyer_id=$2 FOR UPDATE`, id, buyerID).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if state == "cancelled" {
		if err := tx.Commit(); err != nil { http.Error(w, "database error", 500); return }
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "cancelled"})
		return
	}
	if state != "created" {
		http.Error(w, "order cannot be cancelled", http.StatusConflict)
		return
	}
	var hasEvents bool
	err = tx.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM chain_events WHERE order_id=$1)`, id).Scan(&hasEvents)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if hasEvents {
		http.Error(w, "order has chain activity", http.StatusConflict)
		return
	}
	result, err := tx.ExecContext(r.Context(), `UPDATE orders SET state='cancelled',version=version+1 WHERE id=$1 AND buyer_id=$2 AND state='created'`, id, buyerID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		http.Error(w, "order state conflict", http.StatusConflict)
		return
	}
	// Restore only inventory actually reserved by this order.
	_, err = tx.ExecContext(r.Context(), `UPDATE products p SET stock_available=p.stock_available+o.stock_reserved FROM orders o WHERE o.id=$1 AND o.product_id=p.id AND o.stock_reserved>0 AND p.stock_available IS NOT NULL`, id)
	if err != nil {
		http.Error(w, "inventory restore failed", http.StatusInternalServerError)
		return
	}
	_, err = tx.ExecContext(r.Context(), `INSERT INTO order_audit(order_id,actor_id,action,old_state,new_state) VALUES ($1,$2,'cancel','created','cancelled')`, id, buyerID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "cancelled"})
}

// OpenDispute allows either order participant to open a dispute while the
// order is funded or delivered. Evidence references must be opaque IDs from
// a separately authenticated evidence-upload service, not arbitrary URLs.
func (h HTTPHandler) OpenDispute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actorID, ok := authenticatedBuyer(r)
	if !ok {
		actorID, ok = authenticatedSeller(r)
	}
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 1 {
			id = parts[len(parts)-2]
		}
	}
	if !uuidPattern.MatchString(id) {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req struct {
		Reason       string   `json:"reason"`
		EvidenceRefs []string `json:"evidence_refs"`
	}
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if len(req.Reason) < 20 || len(req.Reason) > 2000 || len(req.EvidenceRefs) > 10 {
		http.Error(w, "invalid dispute details", http.StatusBadRequest)
		return
	}
	for _, ref := range req.EvidenceRefs {
		if !uuidPattern.MatchString(ref) {
			http.Error(w, "invalid evidence reference", http.StatusBadRequest)
			return
		}
	}
	disputeID, err := newUUID()
	if err != nil {
		http.Error(w, "service unavailable", http.StatusInternalServerError)
		return
	}
	evidenceJSON, err := json.Marshal(req.EvidenceRefs)
	if err != nil {
		http.Error(w, "invalid evidence", http.StatusBadRequest)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()
	var state string
	err = tx.QueryRowContext(r.Context(), `SELECT state FROM orders WHERE id=$1 AND (buyer_id=$2 OR seller_id=$2) FOR UPDATE`, id, actorID).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if state != "funded" && state != "delivered" {
		http.Error(w, "order cannot be disputed", http.StatusConflict)
		return
	}
	_, err = tx.ExecContext(r.Context(), `INSERT INTO order_disputes(id,order_id,opened_by,reason,evidence_refs) VALUES($1,$2,$3,$4,$5::jsonb)`, disputeID, id, actorID, req.Reason, string(evidenceJSON))
	if err != nil {
		if isUniqueViolation(err) {
			http.Error(w, "active dispute already exists", http.StatusConflict)
			return
		}
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	result, err := tx.ExecContext(r.Context(), `UPDATE orders SET state='disputed',version=version+1 WHERE id=$1 AND state=$2`, id, state)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		http.Error(w, "order state conflict", http.StatusConflict)
		return
	}
	_, err = tx.ExecContext(r.Context(), `INSERT INTO order_audit(order_id,actor_id,action,old_state,new_state) VALUES($1,$2,'dispute_opened',$3,'disputed')`, id, actorID, state)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"dispute_id": disputeID, "status": "open"})
}

// newUUID creates an RFC 4122 version 4 identifier using cryptographic randomness.
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	raw := hex.EncodeToString(b[:])
	return raw[:8] + "-" + raw[8:12] + "-" + raw[12:16] + "-" + raw[16:20] + "-" + raw[20:], nil
}

type disputeListItem struct {
	ID           string          `json:"id"`
	OrderID      string          `json:"order_id"`
	OpenedBy     string          `json:"opened_by"`
	Reason       string          `json:"reason"`
	EvidenceRefs json.RawMessage `json:"evidence_refs"`
	Status       string          `json:"status"`
	CreatedAt    string          `json:"created_at"`
	ResolvedAt   *string         `json:"resolved_at,omitempty"`
}

// ListDisputes returns dispute records only to the buyer or seller of the order.
// Mount at GET /orders/{id}/disputes; POST on the same path opens a dispute.
func (h HTTPHandler) ListDisputes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actorID, ok := authenticatedBuyer(r)
	if !ok {
		actorID, ok = authenticatedSeller(r)
	}
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if h.DB == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 1 {
			id = parts[len(parts)-2]
		}
	}
	if !uuidPattern.MatchString(id) {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT d.id::text,d.order_id::text,d.opened_by::text,d.reason,d.evidence_refs,d.status,d.created_at::text,d.resolved_at::text FROM order_disputes d JOIN orders o ON o.id=d.order_id WHERE d.order_id=$1 AND (o.buyer_id=$2 OR o.seller_id=$2) ORDER BY d.created_at DESC,d.id DESC`, id, actorID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items := make([]disputeListItem, 0)
	for rows.Next() {
		var item disputeListItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.OpenedBy, &item.Reason, &item.EvidenceRefs, &item.Status, &item.CreatedAt, &item.ResolvedAt); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if !json.Valid(item.EvidenceRefs) {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

// isUniqueViolation recognizes PostgreSQL unique_violation without binding the package to a driver.
func isUniqueViolation(err error) bool {
	type sqlStateError interface{ SQLState() string }
	var stateErr sqlStateError
	return errors.As(err, &stateErr) && stateErr.SQLState() == "23505"
}
