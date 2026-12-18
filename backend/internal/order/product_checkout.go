package order

import (
    "database/sql"
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "math/big"
)

// CreateFromProduct creates an order using the active listing's server-side
// seller, chain, token and price. The listing row is locked until the order
// and audit event commit, preventing client price substitution.
func (h HTTPHandler) CreateFromProduct(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost { w.Header().Set("Allow", http.MethodPost); http.Error(w, "method not allowed", 405); return }
    buyerID, ok := authenticatedBuyer(r)
    if !ok { http.Error(w, "unauthorized", 401); return }
    if h.DB == nil { http.Error(w, "service unavailable", 503); return }
    productID := r.PathValue("id")
    if !uuidPattern.MatchString(productID) { http.Error(w, "invalid product id", 400); return }
    var req struct { ID string `json:"id"`; Quantity *int64 `json:"quantity"` }
    if r.Body != nil && r.ContentLength != 0 {
        r.Body = http.MaxBytesReader(w, r.Body, 4096)
        defer r.Body.Close()
        dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields()
        if err := dec.Decode(&req); err != nil { http.Error(w, "invalid request", 400); return }
        var extra any
        if err := dec.Decode(&extra); err != io.EOF { http.Error(w, "invalid request", 400); return }
    }
    quantity := int64(1)
    if req.Quantity != nil { quantity = *req.Quantity }
    if quantity < 1 || quantity > 1000 { http.Error(w, "invalid quantity", 400); return }
    if req.ID == "" {
        var err error
        req.ID, err = newUUID()
        if err != nil { http.Error(w, "id generation failed", 500); return }
    }
    if !uuidPattern.MatchString(req.ID) { http.Error(w, "invalid order id", 400); return }
    tx, err := h.DB.BeginTx(r.Context(), nil)
    if err != nil { http.Error(w, "database error", 500); return }
    defer tx.Rollback()
    var sellerID string
    var chainID int64
    var token []byte
    var amount string
    var stock sql.NullInt64
    err = tx.QueryRowContext(r.Context(), `SELECT p.merchant_account_id::text,p.chain_id,p.token_address,p.price_base_units::text,p.stock_available FROM products p JOIN merchant_profiles m ON m.account_id=p.merchant_account_id WHERE p.id=$1::uuid AND p.status='active' AND m.status='approved' FOR UPDATE OF p,m`, productID).Scan(&sellerID,&chainID,&token,&amount,&stock)
    if errors.Is(err, sql.ErrNoRows) { http.NotFound(w,r); return }
    if err != nil { http.Error(w, "database error", 500); return }
    if sellerID == buyerID { http.Error(w, "cannot buy own product", 409); return }
    unit, valid := new(big.Int).SetString(amount, 10)
    if !valid || unit.Sign() <= 0 { http.Error(w, "invalid product price", 500); return }
    total := new(big.Int).Mul(unit, big.NewInt(quantity))
    if total.BitLen() > 256 { http.Error(w, "order amount too large", 400); return }
    amount = total.String()
    var reserved int64
    if stock.Valid {
        if stock.Int64 < quantity { http.Error(w, "out of stock", 409); return }
        result, err := tx.ExecContext(r.Context(), `UPDATE products SET stock_available=stock_available-$2 WHERE id=$1::uuid AND stock_available >= $2`, productID,quantity)
        if err != nil { http.Error(w, "inventory unavailable", 500); return }
        reserved = quantity
        n, err := result.RowsAffected()
        if err != nil || n != 1 { http.Error(w, "inventory unavailable", 409); return }
    }
    _, err = tx.ExecContext(r.Context(), `INSERT INTO orders(id,buyer_id,seller_id,chain_id,token_address,amount,state,compliance_hold,product_id,stock_reserved,quantity) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6::numeric,'created',true,$7::uuid,$8,$9)`, req.ID,buyerID,sellerID,chainID,token,amount,productID,reserved,quantity)
    if err != nil { http.Error(w, "order could not be created", 409); return }
    _, err = tx.ExecContext(r.Context(), `INSERT INTO order_audit(order_id,actor_id,action,new_state) VALUES($1::uuid,$2::uuid,'create_from_product','created')`, req.ID,buyerID)
    if err != nil { http.Error(w, "order audit unavailable", 500); return }
    if err = tx.Commit(); err != nil { http.Error(w, "database error", 500); return }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(map[string]any{"order_id":req.ID,"product_id":productID,"status":"created","amount_base_units":amount,"quantity":quantity})
}
