package chainwatch

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
)

type PaymentLog struct {
    ChainID int64
    TxHash []byte
    LogIndex int
    BlockHash []byte
    BlockNumber int64
    OrderID string
    TokenAddress []byte
    Amount string
    Confirmations uint64
}

// RecordFinalizedPayment validates a normalized payment event against the
// immutable order terms. RPC/ABI adapters must only call this after verifying
// the canonical block hash and configured confirmation depth.
func RecordFinalizedPayment(ctx context.Context, db *sql.DB, event PaymentLog, requiredConfirmations uint64) error {
    if db == nil { return errors.New("chainwatch database is nil") }
    if event.ChainID <= 0 || len(event.TxHash)!=32 || len(event.BlockHash)!=32 || event.BlockNumber<0 || len(event.TokenAddress)!=20 || event.LogIndex<0 || event.OrderID=="" || event.Amount=="" { return errors.New("invalid payment log") }
    if requiredConfirmations == 0 || event.Confirmations < requiredConfirmations { return errors.New("payment log is not finalized") }
    tx, err := db.BeginTx(ctx,nil)
    if err != nil { return fmt.Errorf("begin payment ingest: %w",err) }
    defer tx.Rollback()
    if err := recordFinalizedPaymentTx(ctx, tx, event, requiredConfirmations); err != nil { return err }
    if err := tx.Commit(); err != nil { return fmt.Errorf("commit payment ingest: %w",err) }
    return nil
}

// recordFinalizedPaymentTx leaves commit and rollback to the caller.
func recordFinalizedPaymentTx(ctx context.Context, tx *sql.Tx, event PaymentLog, requiredConfirmations uint64) error {
    if event.ChainID <= 0 || len(event.TxHash)!=32 || len(event.BlockHash)!=32 || event.BlockNumber<0 || len(event.TokenAddress)!=20 || event.LogIndex<0 || event.OrderID=="" || event.Amount=="" { return errors.New("invalid payment log") }
    if requiredConfirmations == 0 || event.Confirmations < requiredConfirmations { return errors.New("payment log is not finalized") }
    var state string
    var chainID int64
    var token []byte
    var amount string
    err:=tx.QueryRowContext(ctx, `SELECT state,chain_id,token_address,amount::text FROM orders WHERE id=$1::uuid FOR UPDATE`,event.OrderID).Scan(&state,&chainID,&token,&amount)
    if errors.Is(err,sql.ErrNoRows) { return errors.New("payment references unknown order") }
    if err!=nil { return fmt.Errorf("load order: %w",err) }
    if chainID!=event.ChainID || string(token)!=string(event.TokenAddress) || amount!=event.Amount { return errors.New("payment does not match order terms") }
    if state=="created" { return errors.New("order is not payment authorized") }
    if state!="payment_authorized" {
        var exists bool
        err=tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM chain_events WHERE chain_id=$1 AND tx_hash=$2 AND log_index=$3 AND order_id=$4::uuid AND finalized=true AND canonical=true AND block_hash=$5 AND block_number=$6)`,event.ChainID,event.TxHash,event.LogIndex,event.OrderID,event.BlockHash,event.BlockNumber).Scan(&exists)
        if err!=nil { return fmt.Errorf("check indexed payment: %w",err) }
        if exists { return nil }
        return errors.New("order is not awaiting payment")
    }
    inserted,err:=tx.ExecContext(ctx, `INSERT INTO chain_events(chain_id,tx_hash,log_index,block_hash,block_number,order_id,finalized,finalized_at,canonical) VALUES($1,$2,$3,$4,$5,$6::uuid,true,now(),true) ON CONFLICT(chain_id,tx_hash,log_index) DO NOTHING`,event.ChainID,event.TxHash,event.LogIndex,event.BlockHash,event.BlockNumber,event.OrderID)
    if err!=nil { return fmt.Errorf("record chain event: %w",err) }
    insertedCount,err:=inserted.RowsAffected()
    if err!=nil { return fmt.Errorf("check chain event insert: %w",err) }
    if insertedCount!=1 { return errors.New("chain event already indexed or conflicts with another order") }
    result,err:=tx.ExecContext(ctx, `UPDATE orders SET state='funded',compliance_hold=true,version=version+1 WHERE id=$1::uuid AND state='payment_authorized'`,event.OrderID)
    if err!=nil { return fmt.Errorf("fund order: %w",err) }
    n,err:=result.RowsAffected()
    if err!=nil || n!=1 { return errors.New("order funding state conflict") }
    if _,err=tx.ExecContext(ctx, `INSERT INTO order_audit(order_id,actor_id,action,old_state,new_state) VALUES($1::uuid,NULL,'chain_payment_finalized', $2,'funded')`,event.OrderID,state); err!=nil { return fmt.Errorf("audit payment: %w",err) }
    return nil
}
