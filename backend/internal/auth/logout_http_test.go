package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeRevoker struct {
	token string
	now   time.Time
	err   error
	calls int
}

func (f *fakeRevoker) Revoke(token string, now time.Time) error {
	f.token = token
	f.now = now
	f.calls++
	return f.err
}

func TestLogoutRevokesCurrentBearerSession(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	revoker := &fakeRevoker{}
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer current-session")
	rec := httptest.NewRecorder()
	(LogoutHandler{Revoker: revoker, Now: func() time.Time { return now }}).ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("got %d", rec.Code)
	}
	if revoker.calls != 1 || revoker.token != "current-session" || !revoker.now.Equal(now) {
		t.Fatal("session revocation not called correctly")
	}
}

func TestLogoutRejectsWrongMethodAndMissingBearer(t *testing.T) {
	revoker := &fakeRevoker{}
	req := httptest.NewRequest(http.MethodGet, "/auth/logout", nil)
	rec := httptest.NewRecorder()
	(LogoutHandler{Revoker: revoker}).ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method got %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	rec = httptest.NewRecorder()
	(LogoutHandler{Revoker: revoker}).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing bearer got %d", rec.Code)
	}
	if revoker.calls != 0 {
		t.Fatal("revoker called without bearer")
	}
}
