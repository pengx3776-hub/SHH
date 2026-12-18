package auth

import (
	"testing"
	"time"
)

func TestChallengeBindingAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	c, err := NewChallenge("example.com", "https://example.com/login", "0x1111111111111111111111111111111111111111", 1, now)
	if err != nil {
		t.Fatal(err)
	}
	good := func() error {
		return ValidateBinding(c, c.Domain, c.URI, c.Address, c.ChainID, c.Nonce, now.Add(time.Minute))
	}
	if err := good(); err != nil {
		t.Fatalf("valid challenge rejected: %v", err)
	}
	if err := ValidateBinding(c, c.Domain, c.URI, c.Address, c.ChainID, "wrongnonce00000000000000000000000000000000000000000000", now); err == nil {
		t.Fatal("nonce mismatch accepted")
	}
	if err := ValidateBinding(c, c.Domain, c.URI, c.Address, c.ChainID, c.Nonce, c.ExpiresAt); err == nil {
		t.Fatal("expired challenge accepted")
	}
	if _, err := NewChallenge("example.com", "http://example.com/login", "0x1111111111111111111111111111111111111111", 1, now); err == nil {
		t.Fatal("HTTP URI accepted")
	}
}
