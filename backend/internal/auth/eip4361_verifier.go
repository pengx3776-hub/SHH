package auth

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"time"

	ethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// EIP4361Verifier parses a SIWE message and recovers the signer from its
// EIP-191 personal-sign signature. The original message bytes are never changed.
type EIP4361Verifier struct {
	Now    func() time.Time
	MaxAge time.Duration
}

func (v EIP4361Verifier) Verify(message, signature string) (SIWEClaims, error) {
	claims, issuedAt, expiresAt, notBefore, err := parseSIWEMessage(message)
	if err != nil {
		return SIWEClaims{}, err
	}
	now := time.Now().UTC()
	if v.Now != nil {
		now = v.Now().UTC()
	}
	maxAge := v.MaxAge
	if maxAge <= 0 {
		maxAge = 10 * time.Minute
	}
	if issuedAt.After(now.Add(5*time.Minute)) || now.Sub(issuedAt) > maxAge {
		return SIWEClaims{}, errors.New("SIWE message is outside the allowed time window")
	}
	if !expiresAt.IsZero() && !now.Before(expiresAt) {
		return SIWEClaims{}, errors.New("SIWE message has expired")
	}
	if !notBefore.IsZero() && now.Before(notBefore) {
		return SIWEClaims{}, errors.New("SIWE message is not yet valid")
	}
	sig, err := decodeEthereumSignature(signature)
	if err != nil {
		return SIWEClaims{}, err
	}
	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	hash := ethcrypto.Keccak256([]byte(prefix), []byte(message))
	pub, err := ethcrypto.SigToPub(hash, sig)
	if err != nil {
		return SIWEClaims{}, errors.New("invalid EIP-191 signature")
	}
	recovered := strings.ToLower(ethcrypto.PubkeyToAddress(*pub).Hex())
	if recovered != strings.ToLower(claims.Address) {
		return SIWEClaims{}, errors.New("signature address does not match SIWE address")
	}
	return claims, nil
}

func decodeEthereumSignature(value string) ([]byte, error) {
	value = strings.TrimPrefix(value, "0x")
	sig, err := hex.DecodeString(value)
	if err != nil || len(sig) != 65 {
		return nil, errors.New("signature must be a 65-byte hex Ethereum signature")
	}
	if sig[64] >= 27 && sig[64] <= 28 {
		sig[64] -= 27
	}
	if sig[64] > 1 {
		return nil, errors.New("invalid signature recovery id")
	}
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:64])
	if !ethcrypto.ValidateSignatureValues(sig[64], r, s, true) {
		return nil, errors.New("invalid signature values")
	}
	return sig, nil
}

// parseSIWEMessage validates the required EIP-4361 fields. Unknown optional
// fields are preserved in the signed bytes but do not affect the auth claims.
func parseSIWEMessage(message string) (SIWEClaims, time.Time, time.Time, time.Time, error) {
	var zero time.Time
	fail := func(err error) (SIWEClaims, time.Time, time.Time, time.Time, error) {
		return SIWEClaims{}, zero, zero, zero, err
	}
	if message == "" || strings.Contains(message, "\r") {
		return fail(errors.New("invalid SIWE message"))
	}
	lines := strings.Split(message, "\n")
	const suffix = " wants you to sign in with your Ethereum account:"
	if len(lines) < 8 || !strings.HasSuffix(lines[0], suffix) || lines[2] != "" {
		return fail(errors.New("invalid SIWE header"))
	}
	domain := strings.TrimSuffix(lines[0], suffix)
	address := lines[1]
	if domain == "" || strings.ContainsAny(domain, " /\\t") || !validAddress(address) {
		return fail(errors.New("invalid SIWE domain or address"))
	}

	known := []string{"URI", "Version", "Chain ID", "Nonce", "Issued At", "Expiration Time", "Not Before", "Request ID"}
	values := make(map[string]string, len(known))
	for _, line := range lines[3:] {
		for _, key := range known {
			prefix := key + ":"
			if strings.HasPrefix(line, prefix) {
				if _, exists := values[key]; exists {
					return fail(fmt.Errorf("duplicate SIWE field %s", key))
				}
				values[key] = strings.TrimSpace(strings.TrimPrefix(line, prefix))
			}
		}
	}
	for _, key := range []string{"URI", "Version", "Chain ID", "Nonce", "Issued At"} {
		if values[key] == "" {
			return fail(fmt.Errorf("missing SIWE field %s", key))
		}
	}
	if values["Version"] != "1" {
		return fail(errors.New("unsupported SIWE version"))
	}
	chainID, err := strconv.ParseInt(values["Chain ID"], 10, 64)
	if err != nil || chainID <= 0 {
		return fail(errors.New("invalid SIWE chain ID"))
	}
	nonce := values["Nonce"]
	if len(nonce) < 8 {
		return fail(errors.New("invalid SIWE nonce"))
	}
	for _, ch := range nonce {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9') {
			return fail(errors.New("invalid SIWE nonce"))
		}
	}
	parsedURI, err := url.Parse(values["URI"])
	if err != nil || parsedURI.Scheme != "https" || parsedURI.Host == "" || !strings.EqualFold(parsedURI.Host, domain) {
		return fail(errors.New("SIWE URI does not match domain"))
	}
	issuedAt, err := time.Parse(time.RFC3339, values["Issued At"])
	if err != nil {
		return fail(errors.New("invalid SIWE issued-at time"))
	}
	var expiresAt, notBefore time.Time
	if values["Expiration Time"] != "" {
		expiresAt, err = time.Parse(time.RFC3339, values["Expiration Time"])
		if err != nil || !expiresAt.After(issuedAt) {
			return fail(errors.New("invalid SIWE expiration time"))
		}
	}
	if values["Not Before"] != "" {
		notBefore, err = time.Parse(time.RFC3339, values["Not Before"])
		if err != nil {
			return fail(errors.New("invalid SIWE not-before time"))
		}
	}
	claims := SIWEClaims{Domain: domain, URI: values["URI"], Address: strings.ToLower(address), ChainID: chainID, Nonce: nonce}
	return claims, issuedAt.UTC(), expiresAt.UTC(), notBefore.UTC(), nil
}
