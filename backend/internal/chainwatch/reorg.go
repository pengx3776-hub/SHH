package chainwatch

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
)

// RecordReorg invalidates a previously indexed event and freezes its order.
// It deliberately does not rewind financial state automatically: a human
// reconciliation must inspect any downstream delivery or settlement actions.
func RecordReorg(ctx context.Context, db *sql.DB, chainID int64, txHash []byte, logIndex int) error {
    if db == nil { return errors.New("chainwatch database is nil") }
    if chainID <= 0 || len(txHash) != 32 || logIndex < 0 { return errors.New("invalid reorg event identity") }
    tx, err := db.BeginTx(ctx, nil)
    if err != nil { return fmt.Errorf("begin reorg transaction: %w", err) }
    defer tx.Rollback()
    var orderID sql.NullString
    var blockHash []byte
    err = tx.QueryRowContext(ctx, `SELECT order_id::text,block_hash FROM chain_events WHERE chain_id=$1 AND tx_hash=$2 AND log_index=$3 AND canonical=true FOR UPDATE`, chainID, txHash, logIndex).Scan(&orderID, &blockHash)
    if errors.Is(err, sql.ErrNoRows) { return errors.New("canonical chain event not found") }
    if err != nil { return fmt.Errorf("load reorg event: %w", err) }
    result, err := tx.ExecContext(ctx, `UPDATE chain_events SET canonical=false,finalized=false WHERE chain_id=$1 AND tx_hash=$2 AND log_index=$3 AND canonical=true`, chainID, txHash, logIndex)
    if err != nil { return fmt.Errorf("invalidate chain event: %w", err) }
    count, err := result.RowsAffected()
    if err != nil || count != 1 { return errors.New("chain event reorg conflict") }
    if orderID.Valid {
        if _, err = tx.ExecContext(ctx, `UPDATE orders SET compliance_hold=true,version=version+1 WHERE id=$1::uuid`, orderID.String); err != nil { return fmt.Errorf("freeze affected order: %w", err) }
        if _, err = tx.ExecContext(ctx, `INSERT INTO chain_reorg_incidents(chain_id,tx_hash,log_index,order_id,old_block_hash) VALUES($1,$2,$3,$4::uuid,$5)`, chainID, txHash, logIndex, orderID.String, blockHash); err != nil { return fmt.Errorf("record reorg incident: %w", err) }
    } else {
        if _, err = tx.ExecContext(ctx, `INSERT INTO chain_reorg_incidents(chain_id,tx_hash,log_index,old_block_hash) VALUES($1,$2,$3,$4)`, chainID, txHash, logIndex, blockHash); err != nil { return fmt.Errorf("record reorg incident: %w", err) }
    }
    if err = tx.Commit(); err != nil { return fmt.Errorf("commit reorg incident: %w", err) }
    return nil
}
