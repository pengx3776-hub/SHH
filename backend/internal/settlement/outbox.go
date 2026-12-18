package settlement

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
)

type Job struct { ID int64; OrderID string; Action string; Attempts int }

// ClaimNext atomically leases one eligible settlement job. It never signs or
// broadcasts a transaction; a separately configured executor must do that.
func ClaimNext(ctx context.Context, db *sql.DB) (*Job, error) {
    if db == nil { return nil, errors.New("settlement database is nil") }
    tx, err := db.BeginTx(ctx, nil)
    if err != nil { return nil, fmt.Errorf("begin settlement claim: %w", err) }
    defer tx.Rollback()
    var job Job
    err = tx.QueryRowContext(ctx, `
        SELECT q.id, q.order_id::text, q.action, q.attempts
        FROM escrow_outbox q
        JOIN orders o ON o.id=q.order_id
        WHERE q.status IN ('pending','failed')
          AND q.action='release'
          AND o.state='release_pending'
          AND o.compliance_hold=false
        ORDER BY q.created_at, q.id
        FOR UPDATE OF q SKIP LOCKED LIMIT 1
    `).Scan(&job.ID, &job.OrderID, &job.Action, &job.Attempts)
    if errors.Is(err, sql.ErrNoRows) {
        if err := tx.Commit(); err != nil { return nil, fmt.Errorf("finish empty claim: %w", err) }
        return nil, nil
    }
    if err != nil { return nil, fmt.Errorf("select settlement job: %w", err) }
    if _, err := tx.ExecContext(ctx, `UPDATE escrow_outbox SET status='processing', attempts=attempts+1, updated_at=now() WHERE id=$1`, job.ID); err != nil {
        return nil, fmt.Errorf("lease settlement job: %w", err)
    }
    if err := tx.Commit(); err != nil { return nil, fmt.Errorf("commit settlement claim: %w", err) }
    job.Attempts++
    return &job, nil
}

// MarkSubmitted records a transaction hash returned by a trusted chain executor.
func MarkSubmitted(ctx context.Context, db *sql.DB, jobID int64, txHash []byte) error {
    if db == nil { return errors.New("settlement database is nil") }
    if jobID <= 0 || len(txHash) != 32 { return errors.New("invalid settlement submission") }
    result, err := db.ExecContext(ctx, `UPDATE escrow_outbox SET status='submitted', tx_hash=$2, last_error=NULL, updated_at=now() WHERE id=$1 AND status='processing'`, jobID, txHash)
    if err != nil { return fmt.Errorf("record settlement transaction: %w", err) }
    n, err := result.RowsAffected()
    if err != nil { return fmt.Errorf("check settlement update: %w", err) }
    if n != 1 { return errors.New("settlement job is not leased") }
    return nil
}
