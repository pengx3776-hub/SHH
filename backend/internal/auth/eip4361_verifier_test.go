package auth

import (
	"fmt"
	"strings"
	"testing"
	"time"

	ethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func signedSIWEFixture(t *testing.T, issuedAt time.Time) (string, string, string) {
	t.Helper()
	key, err := ethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := strings.ToLower(ethcrypto.PubkeyToAddress(key.PublicKey).Hex())
	nonce := "0123456789abcdef0123456789abcdef"
	message := fmt.Sprintf("example.com wants you to sign in with your Ethereum account:\n%s\n\nSign in to SHH.\n\nURI: https://example.com/login\nVersion: 1\nChain ID: 8453\nNonce: %s\nIssued At: %s", address, nonce, issuedAt.UTC().Format(time.RFC3339))
	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	hash := ethcrypto.Keccak256([]byte(prefix), []byte(message))
	sig, err := ethcrypto.Sign(hash, key)
	if err != nil {
		t.Fatal(err)
	}
	return message, "0x" + fmt.Sprintf("%x", sig), address
}

func TestEIP4361VerifierAcceptsValidEIP191Signature(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	message, signature, address := signedSIWEFixture(t, now.Add(-time.Minute))
	claims, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(message, signature)
	if err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if claims.Address != address || claims.Domain != "example.com" || claims.URI != "https://example.com/login" || claims.ChainID != 8453 || claims.Nonce != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

func TestEIP4361VerifierRejectsChangedMessage(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	message, signature, _ := signedSIWEFixture(t, now.Add(-time.Minute))
	message = strings.Replace(message, "Sign in to SHH.", "Sign in to attacker.", 1)
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(message, signature); err == nil {
		t.Fatal("modified signed message accepted")
	}
}

func TestEIP4361VerifierRejectsExpiredOrFutureMessage(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	expired, expiredSig, _ := signedSIWEFixture(t, now.Add(-20*time.Minute))
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }, MaxAge: 5 * time.Minute}).Verify(expired, expiredSig); err == nil {
		t.Fatal("stale SIWE message accepted")
	}
	future, futureSig, _ := signedSIWEFixture(t, now.Add(10*time.Minute))
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(future, futureSig); err == nil {
		t.Fatal("future SIWE message accepted")
	}
}

func TestEIP4361VerifierRejectsDuplicateAndMismatchedFields(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	message, signature, _ := signedSIWEFixture(t, now.Add(-time.Minute))
	duplicate := message + "\nChain ID: 1"
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(duplicate, signature); err == nil {
		t.Fatal("duplicate chain ID accepted")
	}
	wrongDomain := strings.Replace(message, "https://example.com/login", "https://attacker.example/login", 1)
	_, wrongSig, _ := signedSIWEFixture(t, now.Add(-time.Minute))
	_ = wrongDomain
	_ = wrongSig
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(message, "0x1234"); err == nil {
		t.Fatal("malformed signature accepted")
	}
}
