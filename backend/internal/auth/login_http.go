package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

type SessionIssuer interface {
	Issue(address string, chainID int64) (string, time.Time, error)
}

type LoginHandler struct {
	Store    ChallengeStore
	Verifier SIWEVerifier
	Sessions SessionIssuer
	Now      func() time.Time
}

// ServeHTTP verifies the exact signed SIWE message, atomically consumes its
// challenge, and only then issues a session. The verifier must perform full
// EIP-4361 parsing and EIP-191 signature recovery.
func (h LoginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setAuthNoStoreHeaders(w)
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.Store == nil || h.Verifier == nil || h.Sessions == nil {
		http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req struct {
		Message   string `json:"message"`
		Signature string `json:"signature"`
		Domain    string `json:"domain"`
		URI       string `json:"uri"`
		Address   string `json:"address"`
		ChainID   int64  `json:"chain_id"`
		Nonce     string `json:"nonce"`
	}
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	req.Signature = strings.TrimSpace(req.Signature)
	if req.Message == "" || req.Signature == "" || req.Domain == "" || req.URI == "" || req.Address == "" || req.ChainID <= 0 || req.Nonce == "" {
		http.Error(w, "missing login fields", http.StatusBadRequest)
		return
	}
	now := time.Now().UTC()
	if h.Now != nil {
		now = h.Now().UTC()
	}
	login := LoginRequest{Message: req.Message, Signature: req.Signature, Domain: req.Domain, URI: req.URI, Address: req.Address, ChainID: req.ChainID, Nonce: req.Nonce}
	if err := VerifyLogin(h.Store, h.Verifier, login, now); err != nil {
		http.Error(w, "wallet authentication failed", http.StatusUnauthorized)
		return
	}
	token, expiresAt, err := h.Sessions.Issue(strings.ToLower(req.Address), req.ChainID)
	if err != nil {
		http.Error(w, "session unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token, "token_type": "Bearer", "expires_at": expiresAt.UTC()})
}
