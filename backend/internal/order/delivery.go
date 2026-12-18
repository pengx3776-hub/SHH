package order

import (
    "database/sql"
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "strings"
)

// MarkDelivered records the seller's delivery assertion. It never releases
// escrow funds; buyer confirmation and finalized on-chain settlement remain
// separate, explicitly authorized operations.
func (h HTTPHandler) MarkDelivered(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost { w.Header().Set("Allow", http.MethodPost); http.Error(w, "method not allowed", 405); return }
    sellerID, ok := authenticatedSeller(r)
    if !ok { http.Error(w, "unauthorized", 401); return }
    if h.DB == nil { http.Error(w, "service unavailable", 503); return }
    id := r.PathValue("id")
    if id == "" { parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/"); if len(parts) > 1 { id = parts[len(parts)-2] } }
    if !uuidPattern.MatchString(id) { http.Error(w, "invalid order id", 400); return }
    var req struct { DeliveryRef string `json:"delivery_ref"` }
    r.Body = http.MaxBytesReader(w, r.Body, 4096)
    defer r.Body.Close()
    dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields()
    if err := dec.Decode(&req); err != nil { http.Error(w, "invalid request", 400); return }
    var extra any
    if err := dec.Decode(&extra); err != nil && !errors.Is(err, io.EOF) { http.Error(w, "invalid request", 400); return }
    req.DeliveryRef = strings.TrimSpace(req.DeliveryRef)
    if len(req.DeliveryRef) < 8 || len(req.DeliveryRef) > 512 { http.Error(w, "invalid delivery reference", 400); return }
    tx, err := h.DB.BeginTx(r.Context(), nil)
    if err != nil { http.Error(w, "database error", 500); return }
    defer tx.Rollback()
    var state string
    err = tx.QueryRowContext(r.Context(), `SELECT state FROM orders WHERE id=$1::uuid AND seller_id=$2::uuid FOR UPDATE`, id, sellerID).Scan(&state)
    if errors.Is(err, sql.ErrNoRows) { http.NotFound(w, r); return }
    if err != nil { http.Error(w, "database error", 500); return }
    if state != "funded" { http.Error(w, "order is not funded or cannot be delivered", 409); return }
    result, err := tx.ExecContext(r.Context(), `UPDATE orders SET state='delivered',version=version+1 WHERE id=$1::uuid AND seller_id=$2::uuid AND state='funded'`, id, sellerID)
    if err != nil { http.Error(w, "database error", 500); return }
    n, err := result.RowsAffected()
    if err != nil || n != 1 { http.Error(w, "order state conflict", 409); return }
    _, err = tx.ExecContext(r.Context(), `INSERT INTO order_audit(order_id,actor_id,action,old_state,new_state) VALUES($1::uuid,$2::uuid,'seller_mark_delivered','funded','delivered')`, id, sellerID)
    if err != nil { http.Error(w, "audit unavailable", 500); return }
    _, err = tx.ExecContext(r.Context(), `INSERT INTO order_delivery_refs(order_id,submitted_by,delivery_ref) VALUES($1::uuid,$2::uuid,$3)`, id, sellerID, req.DeliveryRef)
    if err != nil { http.Error(w, "delivery reference could not be saved", 500); return }
    if err = tx.Commit(); err != nil { http.Error(w, "database error", 500); return }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]string{"status":"delivered"})
}
