package auth

import (
	"errors"
	"strings"
	"time"
)

// ChallengeStore must atomically consume only a challenge matching every
// authenticated SIWE field. Mismatches must not burn a valid nonce.
type ChallengeStore interface {
	Save(Challenge) error
	Consume(nonce, domain, uri, address string, chainID int64, now time.Time) (Challenge, error)
}

// SIWEClaims are fields parsed from the exact message whose signature was verified.
type SIWEClaims struct {
	Domain  string
	URI     string
	Address string
	ChainID int64
	Nonce   string
}

// SIWEVerifier must parse the complete EIP-4361 message, verify its EIP-191
// signature, and return claims extracted from that signed message.
type SIWEVerifier interface {
	Verify(message, signature string) (SIWEClaims, error)
}

type LoginRequest struct {
	Message   string
	Signature string
	Domain    string
	URI       string
	Address   string
	ChainID   int64
	Nonce     string
}

// VerifyLogin compares signed message claims with the request and stored
// challenge. Session creation must happen only after this succeeds.
func VerifyLogin(store ChallengeStore, verifier SIWEVerifier, req LoginRequest, now time.Time) error {
	if store == nil || verifier == nil {
		return errors.New("authentication unavailable")
	}
	if req.Message == "" || req.Signature == "" {
		return errors.New("missing SIWE message or signature")
	}
	claims, err := verifier.Verify(req.Message, req.Signature)
	if err != nil {
		return errors.New("invalid wallet signature")
	}
	if !strings.EqualFold(claims.Address, req.Address) || claims.Domain != req.Domain ||
		claims.URI != req.URI || claims.ChainID != req.ChainID || claims.Nonce != req.Nonce {
		return errors.New("signed message claims mismatch")
	}
	_, err = store.Consume(claims.Nonce, claims.Domain, claims.URI, claims.Address, claims.ChainID, now)
	if err != nil {
		return errors.New("challenge missing, expired, mismatched, or already used")
	}
	return nil
}
