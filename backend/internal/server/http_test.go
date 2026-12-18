package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
 "strings"
)

func TestLiveHealthDoesNotRequireDatabase(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
}

func TestReadyHealthFailsClosedWithoutDatabase(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", rec.Code)
	}
}

func TestMerchantRoutesAreMounted(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", rec.Code)
	}
}

func TestWalletAuthRoutesAreMountedAndFailClosedWithoutDatabase(t *testing.T) {
	t.Setenv("AUTH_DOMAIN", "test.example")
	t.Setenv("AUTH_URI", "https://test.example/login")
	t.Setenv("AUTH_CHAIN_ID", "8453")
	h := NewHandler(nil)

	challenge := httptest.NewRequest(http.MethodPost, "/api/auth/challenge", strings.NewReader(`{"address":"0x1111111111111111111111111111111111111111"}`))
	challengeRec := httptest.NewRecorder()
	h.ServeHTTP(challengeRec, challenge)
	if challengeRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("challenge route got %d, want 503", challengeRec.Code)
	}

	login := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{}`))
	loginRec := httptest.NewRecorder()
	h.ServeHTTP(loginRec, login)
	if loginRec.Code != http.StatusBadRequest {
		t.Fatalf("login route got %d, want 400", loginRec.Code)
	}

	logout := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutRec := httptest.NewRecorder()
	h.ServeHTTP(logoutRec, logout)
	if logoutRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("logout route got %d, want 503", logoutRec.Code)
	}
}
