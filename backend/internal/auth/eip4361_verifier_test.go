package auth

import (
	"fmt"
	"strings"
	"testing"
	"time"

	ethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func signSIWEMessage(t *testing.T, message string) (string, string) {
	t.Helper()
	key, err := ethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := strings.ToLower(ethcrypto.PubkeyToAddress(key.PublicKey).Hex())
	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	hash := ethcrypto.Keccak256([]byte(prefix), []byte(message))
	sig, err := ethcrypto.Sign(hash, key)
	if err != nil {
		t.Fatal(err)
	}
	return "0x" + fmt.Sprintf("%x", sig), address
}

func signedSIWEFixture(t *testing.T, issuedAt time.Time) (string, string, string) {
	t.Helper()
	key, err := ethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := strings.ToLower(ethcrypto.PubkeyToAddress(key.PublicKey).Hex())
	nonce := "0123456789abcdef0123456789abcdef"
	message := fmt.Sprintf("test.example wants you to sign in with your Ethereum account:\n%s\n\nSign in to SHH.\n\nURI: https://test.example/login\nVersion: 1\nChain ID: 8453\nNonce: %s\nIssued At: %s", address, nonce, issuedAt.UTC().Format(time.RFC3339))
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
	if claims.Address != address || claims.Domain != "test.example" || claims.URI != "https://test.example/login" || claims.ChainID != 8453 || claims.Nonce != "0123456789abcdef0123456789abcdef" {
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

func TestEIP4361VerifierRejectsStaleAndFutureMessages(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	stale, staleSig, _ := signedSIWEFixture(t, now.Add(-20*time.Minute))
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }, MaxAge: 5 * time.Minute}).Verify(stale, staleSig); err == nil {
		t.Fatal("stale SIWE message accepted")
	}
	future, futureSig, _ := signedSIWEFixture(t, now.Add(10*time.Minute))
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(future, futureSig); err == nil {
		t.Fatal("future SIWE message accepted")
	}
}

func TestEIP4361VerifierRejectsDuplicateAndMalformedFields(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	message, signature, _ := signedSIWEFixture(t, now.Add(-time.Minute))
	duplicate := message + "\nChain ID: 1"
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(duplicate, signature); err == nil {
		t.Fatal("duplicate chain ID accepted")
	}
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(message, "0x1234"); err == nil {
		t.Fatal("malformed signature accepted")
	}
	wrongURI := strings.Replace(message, "https://test.example/login", "http://test.example/login", 1)
	wrongURISig, _ := signSIWEMessage(t, wrongURI)
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(wrongURI, wrongURISig); err == nil {
		t.Fatal("non-HTTPS SIWE URI accepted")
	}
}

func TestEIP4361VerifierHonorsExpirationAndNotBefore(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	message, _, _ := signedSIWEFixture(t, now.Add(-time.Minute))
	expired := message + "\nExpiration Time: 2026-12-18T11:59:00Z"
	expiredSig, _ := signSIWEMessage(t, expired)
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(expired, expiredSig); err == nil {
		t.Fatal("expired SIWE message accepted")
	}
	future := message + "\nNot Before: 2026-12-18T12:01:00Z"
	futureSig, _ := signSIWEMessage(t, future)
	if _, err := (EIP4361Verifier{Now: func() time.Time { return now }}).Verify(future, futureSig); err == nil {
		t.Fatal("not-before constraint ignored")
	}
}
