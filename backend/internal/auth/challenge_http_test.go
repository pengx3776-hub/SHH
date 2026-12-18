package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestChallengeHandlerUsesServerConfiguredBinding(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	store := &memoryStore{}
	h := ChallengeHandler{Store: store, Domain: "example.com", URI: "https://example.com/login", ChainID: 8453, Now: func() time.Time { return now }}
	req := httptest.NewRequest(http.MethodPost, "/auth/challenge", strings.NewReader(`{"address":"0x1111111111111111111111111111111111111111"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if store.challenge.Domain != "example.com" || store.challenge.URI != "https://example.com/login" || store.challenge.ChainID != 8453 {
		t.Fatalf("challenge binding not server-controlled: %#v", store.challenge)
	}
	if store.challenge.ExpiresAt.Sub(now) != 5*time.Minute {
		t.Fatal("unexpected challenge lifetime")
	}
}

func TestChallengeHandlerRejectsClientSuppliedDomainOrChain(t *testing.T) {
	store := &memoryStore{}
	h := ChallengeHandler{Store: store, Domain: "example.com", URI: "https://example.com/login", ChainID: 1}
	req := httptest.NewRequest(http.MethodPost, "/auth/challenge", strings.NewReader(`{"address":"0x1111111111111111111111111111111111111111","domain":"attacker.example","chain_id":999}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func TestChallengeHandlerRejectsInvalidAddressAndMethod(t *testing.T) {
	store := &memoryStore{}
	h := ChallengeHandler{Store: store, Domain: "example.com", URI: "https://example.com/login", ChainID: 1}
	req := httptest.NewRequest(http.MethodPost, "/auth/challenge", strings.NewReader(`{"address":"bad"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/auth/challenge", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}

func TestChallengeHandlerSetsNoStoreHeaders(t *testing.T) {
	store := &memoryStore{}
	h := ChallengeHandler{Store: store, Domain: "example.com", URI: "https://example.com/login", ChainID: 1}
	req := httptest.NewRequest(http.MethodPost, "/auth/challenge", strings.NewReader(`{"address":"0x1111111111111111111111111111111111111111"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assertAuthNoStoreHeaders(t, rec)
}
