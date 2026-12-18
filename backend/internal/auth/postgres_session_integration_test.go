package auth

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pengx3776-hub/SHH/backend/internal/migrations"
)

func TestPostgresSessionLifecycleIntegration(t *testing.T) {
	dsn := os.Getenv("SHH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("SHH_TEST_DATABASE_URL is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err = (migrations.Runner{DB: db}).Apply(ctx); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	issuer := PostgresSessionIssuer{DB: db, TTL: 15 * time.Minute, Now: func() time.Time { return now }}
	address := "0x2222222222222222222222222222222222222222"
	token, expires, err := issuer.Issue(address, 8453)
	if err != nil {
		t.Fatalf("issue first session: %v", err)
	}
	if !expires.Equal(now.Add(15 * time.Minute)) {
		t.Fatalf("unexpected expiry %s", expires)
	}
	var accountID string
	if err = db.QueryRowContext(ctx, `SELECT account_id::text FROM account_wallets WHERE wallet_address=$1 AND chain_id=$2`, address, int64(8453)).Scan(&accountID); err != nil {
		t.Fatalf("first login did not bind wallet to account: %v", err)
	}

	secondToken, _, err := issuer.Issue(address, 8453)
	if err != nil {
		t.Fatalf("issue subsequent session: %v", err)
	}
	var secondAccountID string
	if err = db.QueryRowContext(ctx, `SELECT account_id::text FROM account_wallets WHERE wallet_address=$1 AND chain_id=$2`, address, int64(8453)).Scan(&secondAccountID); err != nil {
		t.Fatal(err)
	}
	if secondAccountID != accountID {
		t.Fatalf("wallet was rebound to another account: %s != %s", secondAccountID, accountID)
	}
	if err = issuer.Revoke(secondToken, now.Add(time.Second)); err != nil {
		t.Fatalf("revoke second session: %v", err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, ok := SessionFromContext(r.Context())
		if !ok || identity.AccountID != accountID || identity.Address != address || identity.ChainID != 8453 {
			t.Errorf("unexpected session identity: %#v, ok=%v", identity, ok)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	handler := SessionMiddleware{DB: db, Now: func() time.Time { return now }, Next: next}
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("valid session got %d", rec.Code)
	}
	if err = issuer.Revoke(token, now.Add(time.Second)); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session got %d, want 401", rec.Code)
	}
}
