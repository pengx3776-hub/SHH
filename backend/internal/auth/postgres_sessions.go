package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

type PostgresSessionIssuer struct {
	DB  *sql.DB
	TTL time.Duration
	Now func() time.Time
}

// Issue provisions the wallet's account on first login and creates its session
// in one transaction. Only the hash of the bearer token is persisted.
func (s PostgresSessionIssuer) Issue(address string, chainID int64) (string, time.Time, error) {
	if s.DB == nil || !validAddress(address) || chainID <= 0 {
		return "", time.Time{}, errors.New("session store unavailable or invalid identity")
	}
	address = strings.ToLower(address)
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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", time.Time{}, err
	}
	defer tx.Rollback()

	var accountID string
	err = tx.QueryRowContext(ctx, `SELECT account_id::text FROM account_wallets WHERE wallet_address=$1 AND chain_id=$2`, address, chainID).Scan(&accountID)
	if errors.Is(err, sql.ErrNoRows) {
		var createdAccountID string
		if err = tx.QueryRowContext(ctx, `INSERT INTO accounts(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&createdAccountID); err != nil {
			return "", time.Time{}, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO account_wallets(account_id,wallet_address,chain_id) VALUES($1,$2,$3) ON CONFLICT(wallet_address,chain_id) DO NOTHING`, createdAccountID, address, chainID); err != nil {
			return "", time.Time{}, err
		}
		if err = tx.QueryRowContext(ctx, `SELECT account_id::text FROM account_wallets WHERE wallet_address=$1 AND chain_id=$2`, address, chainID).Scan(&accountID); err != nil {
			return "", time.Time{}, err
		}
		if accountID != createdAccountID {
			if _, err = tx.ExecContext(ctx, `DELETE FROM accounts WHERE id=$1`, createdAccountID); err != nil {
				return "", time.Time{}, err
			}
		}
	} else if err != nil {
		return "", time.Time{}, err
	}

	if _, err = tx.ExecContext(ctx, `INSERT INTO wallet_sessions(token_hash,wallet_address,chain_id,created_at,expires_at) VALUES($1,$2,$3,$4,$5)`, digest[:], address, chainID, now, expires); err != nil {
		return "", time.Time{}, err
	}
	if err = tx.Commit(); err != nil {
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
