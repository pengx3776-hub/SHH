package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

type sessionContextKey struct{}
type SessionIdentity struct {
	AccountID string
	Address   string
	ChainID   int64
}

func SessionFromContext(ctx context.Context) (SessionIdentity, bool) {
	v, ok := ctx.Value(sessionContextKey{}).(SessionIdentity)
	return v, ok
}

type SessionMiddleware struct {
	DB   *sql.DB
	Now  func() time.Time
	Next http.Handler
}

func (m SessionMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if m.DB == nil || m.Next == nil {
		http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
		return
	}
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	digest := sha256.Sum256([]byte(token))
	now := time.Now().UTC()
	if m.Now != nil {
		now = m.Now().UTC()
	}
	var identity SessionIdentity
	err := m.DB.QueryRowContext(r.Context(), `SELECT aw.account_id::text,ws.wallet_address,ws.chain_id FROM wallet_sessions ws JOIN account_wallets aw ON aw.wallet_address=ws.wallet_address AND aw.chain_id=ws.chain_id WHERE ws.token_hash=$1 AND ws.revoked_at IS NULL AND ws.expires_at>$2`, digest[:], now).Scan(&identity.AccountID, &identity.Address, &identity.ChainID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
		return
	}
	m.Next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionContextKey{}, identity)))
}
