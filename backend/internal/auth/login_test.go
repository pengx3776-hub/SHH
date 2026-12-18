package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type memoryStore struct {
	challenge Challenge
	used      bool
}

func (m *memoryStore) Save(c Challenge) error { m.challenge = c; m.used = false; return nil }
func (m *memoryStore) Consume(nonce, domain, uri, address string, chainID int64, now time.Time) (Challenge, error) {
	c := m.challenge
	if m.used || nonce != c.Nonce || domain != c.Domain || uri != c.URI || !strings.EqualFold(address, c.Address) || chainID != c.ChainID || now.Before(c.IssuedAt) || !now.Before(c.ExpiresAt) {
		return Challenge{}, errors.New("not available")
	}
	m.used = true
	return c, nil
}

type testVerifier struct {
	claims SIWEClaims
	err    error
}

func (v testVerifier) Verify(message, signature string) (SIWEClaims, error) { return v.claims, v.err }

func newLoginFixture(t *testing.T) (time.Time, Challenge, *memoryStore, LoginRequest, testVerifier) {
	t.Helper()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	c, err := NewChallenge("example.com", "https://example.com/login", "0x1111111111111111111111111111111111111111", 1, now)
	if err != nil {
		t.Fatal(err)
	}
	store := &memoryStore{challenge: c}
	req := LoginRequest{Message: "siwe", Signature: "sig", Domain: c.Domain, URI: c.URI, Address: c.Address, ChainID: c.ChainID, Nonce: c.Nonce}
	claims := SIWEClaims{Domain: c.Domain, URI: c.URI, Address: c.Address, ChainID: c.ChainID, Nonce: c.Nonce}
	return now, c, store, req, testVerifier{claims: claims}
}

func TestVerifyLoginConsumesNonceOnce(t *testing.T) {
	now, _, store, req, verifier := newLoginFixture(t)
	if err := VerifyLogin(store, verifier, req, now); err != nil {
		t.Fatalf("valid login rejected: %v", err)
	}
	if err := VerifyLogin(store, verifier, req, now); err == nil {
		t.Fatal("replayed nonce accepted")
	}
}

func TestVerifyLoginMismatchDoesNotBurnNonce(t *testing.T) {
	now, _, store, req, verifier := newLoginFixture(t)
	bad := req
	bad.Domain = "attacker.example"
	if err := VerifyLogin(store, verifier, bad, now); err == nil {
		t.Fatal("request mismatch accepted")
	}
	if err := VerifyLogin(store, verifier, req, now); err != nil {
		t.Fatalf("valid challenge was consumed by mismatch: %v", err)
	}
}

func TestVerifyLoginRejectsSignedClaimMismatch(t *testing.T) {
	now, _, store, req, verifier := newLoginFixture(t)
	verifier.claims.Domain = "attacker.example"
	if err := VerifyLogin(store, verifier, req, now); err == nil {
		t.Fatal("signed domain mismatch accepted")
	}
	if store.used {
		t.Fatal("mismatched signed claims consumed nonce")
	}
}

func TestVerifyLoginRejectsWrongSigner(t *testing.T) {
	now, _, store, req, verifier := newLoginFixture(t)
	verifier.claims.Address = "0x2222222222222222222222222222222222222222"
	if err := VerifyLogin(store, verifier, req, now); err == nil {
		t.Fatal("wrong signer accepted")
	}
}

func TestVerifyLoginRejectsVerifierError(t *testing.T) {
	now, _, store, req, verifier := newLoginFixture(t)
	verifier.err = errors.New("invalid signature")
	if err := VerifyLogin(store, verifier, req, now); err == nil {
		t.Fatal("invalid signature accepted")
	}
}
