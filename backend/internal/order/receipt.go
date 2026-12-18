package order

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// ConfirmReceipt records the buyer's receipt confirmation and queues an
// idempotent escrow release request. It does not submit a blockchain tx.
func (h HTTPHandler) ConfirmReceipt(w http.ResponseWriter, r *http.Request) {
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
		if len(parts) > 1 { id = parts[len(parts)-2] }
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
	err = tx.QueryRowContext(r.Context(),
		`SELECT state FROM orders WHERE id=$1::uuid AND buyer_id=$2::uuid FOR UPDATE`,
		id, buyerID).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if state == "release_pending" {
		if err := tx.Commit(); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "release_pending"})
		return
	}
	if state != "delivered" {
		http.Error(w, "order is not delivered or cannot be confirmed", http.StatusConflict)
		return
	}

	result, err := tx.ExecContext(r.Context(),
		`UPDATE orders SET state='release_pending', version=version+1 WHERE id=$1::uuid AND buyer_id=$2::uuid AND state='delivered'`,
		id, buyerID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		http.Error(w, "order state conflict", http.StatusConflict)
		return
	}
	if _, err = tx.ExecContext(r.Context(),
		`INSERT INTO escrow_outbox(order_id,action) VALUES($1::uuid,'release') ON CONFLICT(order_id,action) DO NOTHING`, id); err != nil {
		http.Error(w, "settlement request unavailable", http.StatusInternalServerError)
		return
	}
	if _, err = tx.ExecContext(r.Context(),
		`INSERT INTO order_audit(order_id,actor_id,action,old_state,new_state) VALUES($1::uuid,$2::uuid,'buyer_confirm_receipt','delivered','release_pending')`,
		id, buyerID); err != nil {
		http.Error(w, "audit unavailable", http.StatusInternalServerError)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "release_pending"})
}
