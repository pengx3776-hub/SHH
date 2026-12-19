package auth

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestSessionMiddlewareRejectsMissingAndInvalidBearer(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Fatal("handler must not be called") })
	m := SessionMiddleware{DB: db, Next: next}
	for _, header := range []string{"", "Basic abc", "Bearer ", "Bearer a b"} {
		req := httptest.NewRequest(http.MethodGet, "/private", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("header %q got %d", header, rec.Code)
		}
	}
}

func TestSessionMiddlewareLoadsIdentityAndAddsContext(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	token := "opaque-bearer-token"
	mock.ExpectQuery(regexp.QuoteMeta("SELECT aw.account_id::text,ws.wallet_address,ws.chain_id FROM wallet_sessions ws JOIN account_wallets aw ON aw.wallet_address=ws.wallet_address AND aw.chain_id=ws.chain_id WHERE ws.token_hash=$1 AND ws.revoked_at IS NULL AND ws.expires_at>$2")).WithArgs(sqlmock.AnyArg(), now).WillReturnRows(sqlmock.NewRows([]string{"account_id", "wallet_address", "chain_id"}).AddRow("123e4567-e89b-12d3-a456-426614174001", "0x1111111111111111111111111111111111111111", int64(8453)))
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		id, ok := SessionFromContext(r.Context())
		if !ok {
			t.Fatal("identity missing")
		}
		if id.AccountID != "123e4567-e89b-12d3-a456-426614174001" || id.Address != "0x1111111111111111111111111111111111111111" || id.ChainID != 8453 {
			t.Fatalf("unexpected identity: %#v", id)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m := SessionMiddleware{DB: db, Now: func() time.Time { return now }, Next: next}
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || !called {
		t.Fatalf("got %d called=%v", rec.Code, called)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSessionMiddlewareRejectsExpiredOrRevokedSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	mock.ExpectQuery("SELECT aw.account_id::text,ws.wallet_address,ws.chain_id FROM wallet_sessions ws JOIN account_wallets aw ON aw.wallet_address=ws.wallet_address AND aw.chain_id=ws.chain_id").WithArgs(sqlmock.AnyArg(), now).WillReturnError(sql.ErrNoRows)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Fatal("handler must not be called") })
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer expired-or-revoked")
	rec := httptest.NewRecorder()
	(SessionMiddleware{DB: db, Now: func() time.Time { return now }, Next: next}).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSessionMiddlewareReturnsServiceUnavailableOnDatabaseFailure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	mock.ExpectQuery("SELECT aw.account_id::text,ws.wallet_address,ws.chain_id FROM wallet_sessions ws JOIN account_wallets aw ON aw.wallet_address=ws.wallet_address AND aw.chain_id=ws.chain_id").WithArgs(sqlmock.AnyArg(), now).WillReturnError(sqlmock.ErrCancelled)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Fatal("handler must not be called") })
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	(SessionMiddleware{DB: db, Now: func() time.Time { return now }, Next: next}).ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", rec.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSessionMiddlewareWithoutDatabase(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Fatal("handler must not be called") })
	m := SessionMiddleware{Next: next}
	for _, tc := range []struct {
		header string
		want   int
	}{
		{"", http.StatusUnauthorized},
		{"Basic abc", http.StatusUnauthorized},
		{"Bearer ", http.StatusUnauthorized},
		{"Bearer a b", http.StatusUnauthorized},
		{"Bearer token", http.StatusServiceUnavailable},
	} {
		req := httptest.NewRequest(http.MethodGet, "/private", nil)
		req.Header.Set("Authorization", tc.header)
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("header %q: got %d, want %d", tc.header, rec.Code, tc.want)
		}
	}
}
