package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

type PostgresSessionIssuer struct {
	DB  *sql.DB
	TTL time.Duration
	Now func() time.Time
}

// Issue returns a high-entropy opaque bearer token and persists only its SHA-256 hash.
func (s PostgresSessionIssuer) Issue(address string, chainID int64) (string, time.Time, error) {
	if s.DB == nil || !validAddress(address) || chainID <= 0 {
		return "", time.Time{}, errors.New("session store unavailable or invalid identity")
	}
	ttl := s.TTL
	if ttl <= 0 || ttl > 24*time.Hour {
		ttl = 15 * time.Minute
	}
	now := time.Now().UTC()
	if s.Now != nil {
		now = s.Now().UTC()
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	digest := sha256.Sum256([]byte(token))
	expires := now.Add(ttl)
	_, err := s.DB.ExecContext(context.Background(), `INSERT INTO wallet_sessions(token_hash,wallet_address,chain_id,created_at,expires_at) VALUES($1,$2,$3,$4,$5)`, digest[:], address, chainID, now, expires)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

// Revoke invalidates a token without storing or looking up its plaintext value.
func (s PostgresSessionIssuer) Revoke(token string, now time.Time) error {
	if s.DB == nil || token == "" {
		return errors.New("invalid session")
	}
	digest := sha256.Sum256([]byte(token))
	result, err := s.DB.ExecContext(context.Background(), `UPDATE wallet_sessions SET revoked_at=$1 WHERE token_hash=$2 AND revoked_at IS NULL AND expires_at>$1`, now.UTC(), digest[:])
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("session not found")
	}
	return nil
}
