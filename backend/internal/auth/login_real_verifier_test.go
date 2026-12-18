package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func TestLoginHandlerUsesRealEIP4361VerifierEndToEnd(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	key, err := ethcrypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := strings.ToLower(ethcrypto.PubkeyToAddress(key.PublicKey).Hex())
	challenge, err := NewChallenge("test.example", "https://test.example/login", address, 8453, now)
	if err != nil {
		t.Fatal(err)
	}
	store := &memoryStore{challenge: challenge}
	message := fmt.Sprintf("test.example wants you to sign in with your Ethereum account:\n%s\n\nSign in to SHH.\n\nURI: %s\nVersion: 1\nChain ID: %d\nNonce: %s\nIssued At: %s", address, challenge.URI, challenge.ChainID, challenge.Nonce, now.Format(time.RFC3339))
	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	hash := ethcrypto.Keccak256([]byte(prefix), []byte(message))
	sig, err := ethcrypto.Sign(hash, key)
	if err != nil {
		t.Fatal(err)
	}
	sessions := &testSessions{token: "real-verifier-session", expires: now.Add(15 * time.Minute)}
	handler := LoginHandler{
		Store: store,
		Verifier: EIP4361Verifier{Now: func() time.Time { return now }},
		Sessions: sessions,
		Now: func() time.Time { return now },
	}
	payload, err := json.Marshal(map[string]any{
		"message": message,
		"signature": "0x" + fmt.Sprintf("%x", sig),
		"domain": challenge.Domain,
		"uri": challenge.URI,
		"address": challenge.Address,
		"chain_id": challenge.ChainID,
		"nonce": challenge.Nonce,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(string(payload)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid signed login got %d: %s", rec.Code, rec.Body.String())
	}
	if sessions.calls != 1 {
		t.Fatalf("expected one session, got %d", sessions.calls)
	}
	if store.used != true {
		t.Fatal("challenge was not consumed")
	}
}
