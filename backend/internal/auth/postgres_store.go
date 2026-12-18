package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type PostgresChallengeStore struct{ DB *sql.DB }

func (s PostgresChallengeStore) Save(c Challenge) error {
	if s.DB == nil {
		return errors.New("challenge database unavailable")
	}
	_, err := s.DB.ExecContext(context.Background(),
		`INSERT INTO auth_challenges(nonce,domain,uri,address,chain_id,issued_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7)`,
		c.Nonce, c.Domain, c.URI, c.Address, c.ChainID, c.IssuedAt, c.ExpiresAt)
	return err
}

// Consume uses one conditional DELETE. A mismatched request cannot consume
// another valid login challenge, and concurrent requests cannot both succeed.
func (s PostgresChallengeStore) Consume(nonce, domain, uri, address string, chainID int64, now time.Time) (Challenge, error) {
	if s.DB == nil {
		return Challenge{}, errors.New("challenge database unavailable")
	}
	var c Challenge
	err := s.DB.QueryRowContext(context.Background(),
		`DELETE FROM auth_challenges
   WHERE nonce=$1 AND domain=$2 AND uri=$3 AND lower(address)=lower($4)
     AND chain_id=$5 AND issued_at<=$6 AND expires_at>$6
   RETURNING domain,uri,address,chain_id,nonce,issued_at,expires_at`,
		nonce, domain, uri, strings.ToLower(address), chainID, now.UTC()).Scan(&c.Domain, &c.URI, &c.Address, &c.ChainID, &c.Nonce, &c.IssuedAt, &c.ExpiresAt)
	if err != nil {
		return Challenge{}, err
	}
	return c, nil
}
