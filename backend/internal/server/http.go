package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
	"github.com/pengx3776-hub/SHH/backend/internal/merchant"
	"github.com/pengx3776-hub/SHH/backend/internal/order"
)

// NewHandler assembles the HTTP API. The caller owns DB lifecycle and server
// configuration; readiness fails closed until the database responds to Ping.
func NewHandler(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		if db == nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
	})

	chainID, _ := strconv.ParseInt(os.Getenv("AUTH_CHAIN_ID"), 10, 64)
	challengeStore := auth.PostgresChallengeStore{DB: db}
	sessionIssuer := auth.PostgresSessionIssuer{DB: db}
	mux.Handle("POST /api/auth/challenge", auth.ChallengeHandler{
		Store: challengeStore,
		Domain: os.Getenv("AUTH_DOMAIN"),
		URI: os.Getenv("AUTH_URI"),
		ChainID: chainID,
	})
	mux.Handle("POST /api/auth/login", auth.LoginHandler{
		Store: challengeStore,
		Verifier: auth.EIP4361Verifier{},
		Sessions: sessionIssuer,
	})
	mux.Handle("POST /api/auth/logout", auth.SessionMiddleware{
		DB: db,
		Next: auth.LogoutHandler{Revoker: sessionIssuer},
	})

	merchant.RegisterRoutes(mux, db)
	order.RegisterRoutes(mux, db)
	return mux
}
