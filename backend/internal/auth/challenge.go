package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"time"
)

type Challenge struct {
	Domain    string
	URI       string
	Address   string
	ChainID   int64
	Nonce     string
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// NewChallenge creates a short-lived, single-use login challenge.
// Persistence and atomic consume must be provided by the caller.
func NewChallenge(domain, uri, address string, chainID int64, now time.Time) (Challenge, error) {
	if domain == "" || strings.ContainsAny(domain, " /\\t\\r\\n") || chainID <= 0 || !validAddress(address) {
		return Challenge{}, errors.New("invalid challenge parameters")
	}
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Scheme != "https" || parsed.Host != domain || parsed.User != nil {
		return Challenge{}, errors.New("URI must be HTTPS on the requested domain")
	}
	var raw [24]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return Challenge{}, err
	}
	return Challenge{
		Domain: domain, URI: uri, Address: strings.ToLower(address), ChainID: chainID,
		Nonce: hex.EncodeToString(raw[:]), IssuedAt: now.UTC(), ExpiresAt: now.UTC().Add(5 * time.Minute),
	}, nil
}

func validAddress(address string) bool {
	if len(address) != 42 || !strings.HasPrefix(address, "0x") {
		return false
	}
	_, err := hex.DecodeString(address[2:])
	return err == nil
}

// ValidateBinding checks that a submitted SIWE message matches the stored
// challenge. Signature recovery and atomic nonce consumption are separate
// mandatory steps and must happen before issuing a session.
func ValidateBinding(stored Challenge, domain, uri, address string, chainID int64, nonce string, now time.Time) error {
	if now.Before(stored.IssuedAt) || !now.Before(stored.ExpiresAt) {
		return errors.New("challenge expired")
	}
	if stored.Domain != domain || stored.URI != uri || stored.Address != strings.ToLower(address) ||
		stored.ChainID != chainID || stored.Nonce != nonce || len(nonce) != 48 {
		return errors.New("challenge binding mismatch")
	}
	return nil
}
