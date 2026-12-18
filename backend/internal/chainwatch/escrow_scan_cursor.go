package chainwatch

import (
 "context"
 "database/sql"
 "errors"
 "math"
 "github.com/ethereum/go-ethereum/common"
)

// EscrowScanCursor stores the next block to scan for a configured stream.
type EscrowScanCursor struct { DB *sql.DB }

func (s EscrowScanCursor) Init(ctx context.Context) error {
 if s.DB == nil { return errors.New("missing cursor database") }
 _, err := s.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS escrow_scan_cursors (
 chain_id INTEGER NOT NULL CHECK (chain_id = 97),
 contract_address BYTEA NOT NULL CHECK (octet_length(contract_address) = 20),
 event_topic BYTEA NOT NULL CHECK (octet_length(event_topic) = 32),
 next_block BIGINT NOT NULL CHECK (next_block >= 0),
 PRIMARY KEY (chain_id, contract_address, event_topic)
 )`)
 return err
}

func (s EscrowScanCursor) Load(ctx context.Context, contract common.Address, topic common.Hash, initial uint64) (uint64,error) {
 if s.DB == nil || contract == (common.Address{}) || topic == (common.Hash{}) || initial > math.MaxInt64 { return 0, errors.New("invalid cursor configuration") }
 _, err := s.DB.ExecContext(ctx, `INSERT INTO escrow_scan_cursors (chain_id,contract_address,event_topic,next_block) VALUES (97,$1,$2,$3) ON CONFLICT DO NOTHING`,contract.Bytes(),topic.Bytes(),int64(initial))
 if err != nil { return 0,err }
 var next int64
 err = s.DB.QueryRowContext(ctx,`SELECT next_block FROM escrow_scan_cursors WHERE chain_id=97 AND contract_address=$1 AND event_topic=$2`,contract.Bytes(),topic.Bytes()).Scan(&next)
 if err != nil { return 0,err }
 if next < 0 { return 0,errors.New("invalid stored cursor") }
 return uint64(next),nil
}

// Advance must only be called after all events in the scanned range have
// been durably processed. A stale worker cannot overwrite a newer cursor.
func (s EscrowScanCursor) Advance(ctx context.Context, contract common.Address, topic common.Hash, previous,next uint64) error {
 if s.DB == nil || contract == (common.Address{}) || topic == (common.Hash{}) || next <= previous || next > math.MaxInt64 || next-previous > 500 { return errors.New("invalid cursor advancement") }
 result,err := s.DB.ExecContext(ctx,`UPDATE escrow_scan_cursors SET next_block=$1 WHERE chain_id=97 AND contract_address=$2 AND event_topic=$3 AND next_block=$4`,int64(next),contract.Bytes(),topic.Bytes(),int64(previous))
 if err != nil { return err }
 n,err := result.RowsAffected()
 if err != nil { return err }
 if n != 1 { return errors.New("escrow cursor changed concurrently") }
 return nil
}
