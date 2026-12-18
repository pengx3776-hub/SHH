package auth

import (
 "context"
 "database/sql"
 "errors"
 "time"
)

type PostgresChallengeStore struct { DB *sql.DB }

func (s PostgresChallengeStore) Save(c Challenge) error {
 if s.DB == nil { return errors.New("challenge database unavailable") }
 _, err := s.DB.ExecContext(context.Background(),
  `INSERT INTO auth_challenges(nonce,domain,uri,address,chain_id,issued_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7)`,
  c.Nonce,c.Domain,c.URI,c.Address,c.ChainID,c.IssuedAt,c.ExpiresAt)
 return err
}

// Consume uses DELETE ... RETURNING so concurrent login attempts cannot both
// consume the same nonce. The database operation is the single-use boundary.
func (s PostgresChallengeStore) Consume(nonce string, now time.Time) (Challenge,error) {
 if s.DB == nil { return Challenge{},errors.New("challenge database unavailable") }
 var c Challenge
 err:=s.DB.QueryRowContext(context.Background(),
  `DELETE FROM auth_challenges WHERE nonce=$1 AND expires_at>$2 RETURNING domain,uri,address,chain_id,nonce,issued_at,expires_at`,
  nonce,now.UTC()).Scan(&c.Domain,&c.URI,&c.Address,&c.ChainID,&c.Nonce,&c.IssuedAt,&c.ExpiresAt)
 if err != nil { return Challenge{},err }
 return c,nil
}
