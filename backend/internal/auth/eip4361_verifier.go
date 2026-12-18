package auth

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	ethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// EIP4361Verifier parses the signed SIWE message and verifies its EIP-191
// personal-sign signature. It deliberately verifies the exact message bytes.
type EIP4361Verifier struct {
	Now     func() time.Time
	MaxAge  time.Duration
}

func (v EIP4361Verifier) Verify(message, signature string) (SIWEClaims, error) {
	claims, issuedAt, expiresAt, err := parseSIWEMessage(message)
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
	sig, err := ethcrypto.DecodeHex(value)
	if err != nil || len(sig) != 65 {
		return nil, errors.New("signature must be a 65-byte hex Ethereum signature")
	}
	if sig[64] >= 27 && sig[64] <= 28 {
		sig[64] -= 27
	}
	if sig[64] > 1 {
		return nil, errors.New("invalid signature recovery id")
	}
	if !ethcrypto.ValidateSignatureValues(sig[64], newBigInt(sig[32:64]), newBigInt(sig[:32]), true) {
		return nil, errors.New("invalid signature values")
	}
	return sig, nil
}

// parseSIWEMessage implements the required EIP-4361 fields and rejects
// duplicate or malformed fields rather than guessing their meaning.
func parseSIWEMessage(message string) (SIWEClaims, time.Time, time.Time, error) {
	var zero time.Time
	if message == "" || strings.Contains(message, "\r") {
		return SIWEClaims{}, zero, zero, errors.New("invalid SIWE message")
	}
	lines := strings.Split(message, "\n")
	if len(lines) < 8 || !strings.HasSuffix(lines[1], " wants you to sign in with your Ethereum account:") || lines[3] != "" {
		return SIWEClaims{}, zero, zero, errors.New("invalid SIWE header")
	}
	domain := strings.TrimSuffix(lines[1], " wants you to sign in with your Ethereum account:")
	address := lines[2]
	if domain == "" || strings.ContainsAny(domain, " /\\t") || !validAddress(address) {
		return SIWEClaims{}, zero, zero, errors.New("invalid SIWE domain or address")
	}
	values := map[string]string{}
	known := map[string]bool{
		"URI": true, "Version": true, "Chain ID": true, "Nonce": true,
		"Issued At": true, "Expiration Time": true, "Not Before": true, "Request ID": true,
	}
	for _, line := range lines[4:] {
		for key := range known {
			prefix := key + ":"
			if strings.HasPrefix(line, prefix) {
				if _, exists := values[key]; exists {
					return SIWEClaims{}, zero, zero, fmt.Errorf("duplicate SIWE field %s", key)
				}
				values[key] = strings.TrimSpace(strings.TrimPrefix(line, prefix))
			}
		}
	}
	for _, key := range []string{"URI", "Version", "Chain ID", "Nonce", "Issued At"} {
		if values[key] == "" {
			return SIWEClaims{}, zero, zero, fmt.Errorf("missing SIWE field %s", key)
		}
	}
	if values["Version"] != "1" {
		return SIWEClaims{}, zero, zero, errors.New("unsupported SIWE version")
	}
	chainID, err := strconv.ParseInt(values["Chain ID"], 10, 64)
	if err != nil || chainID <= 0 {
		return SIWEClaims{}, zero, zero, errors.New("invalid SIWE chain ID")
	}
	nonce := values["Nonce"]
	if len(nonce) < 8 {
		return SIWEClaims{}, zero, zero, errors.New("invalid SIWE nonce")
	}
	for _, ch := range nonce {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9') {
			return SIWEClaims{}, zero, zero, errors.New("invalid SIWE nonce")
		}
	}
	parsedURI, err := url.Parse(values["URI"])
	if err != nil || parsedURI.Scheme == "" || parsedURI.Host == "" || !strings.EqualFold(parsedURI.Host, domain) {
		return SIWEClaims{}, zero, zero, errors.New("SIWE URI does not match domain")
	}
	issuedAt, err := time.Parse(time.RFC3339, values["Issued At"])
	if err != nil {
		return SIWEClaims{}, zero, zero, errors.New("invalid SIWE issued-at time")
	}
	var expiresAt time.Time
	if values["Expiration Time"] != "" {
		expiresAt, err = time.Parse(time.RFC3339, values["Expiration Time"])
		if err != nil || !expiresAt.After(issuedAt) {
			return SIWEClaims{}, zero, zero, errors.New("invalid SIWE expiration time")
		}
	}
	if values["Not Before"] != "" {
		notBefore, parseErr := time.Parse(time.RFC3339, values["Not Before"])
		if parseErr != nil {
			return SIWEClaims{}, zero, zero, errors.New("invalid SIWE not-before time")
		}
		if time.Now().UTC().Before(notBefore) {
			return SIWEClaims{}, zero, zero, errors.New("SIWE message is not yet valid")
		}
	}
	return SIWEClaims{Domain: domain, URI: values["URI"], Address: strings.ToLower(address), ChainID: chainID, Nonce: nonce}, issuedAt.UTC(), expiresAt.UTC(), nil
}
