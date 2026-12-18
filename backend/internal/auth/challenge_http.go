package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

type ChallengeHandler struct {
	Store   ChallengeStore
	Domain  string
	URI     string
	ChainID int64
	Now     func() time.Time
}

// ServeHTTP issues a short-lived SIWE challenge for a server-configured
// domain, URI and chain. Clients cannot choose the trusted origin or chain.
func (h ChallengeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setAuthNoStoreHeaders(w)
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.Store == nil || h.Domain == "" || h.URI == "" || h.ChainID <= 0 {
		http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req struct {
		Address string `json:"address"`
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
	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	now := time.Now().UTC()
	if h.Now != nil {
		now = h.Now().UTC()
	}
	challenge, err := NewChallenge(h.Domain, h.URI, req.Address, h.ChainID, now)
	if err != nil {
		http.Error(w, "invalid wallet address", http.StatusBadRequest)
		return
	}
	if err = h.Store.Save(challenge); err != nil {
		http.Error(w, "challenge unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"domain": challenge.Domain, "uri": challenge.URI, "address": challenge.Address, "chain_id": challenge.ChainID, "nonce": challenge.Nonce, "issued_at": challenge.IssuedAt, "expires_at": challenge.ExpiresAt})
}
