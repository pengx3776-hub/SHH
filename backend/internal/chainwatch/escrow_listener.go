package chainwatch

import (
 "context"
 "database/sql"
 "errors"
 "fmt"
)

// ConfirmedEscrowEvent must be decoded from the exact canonical receipt log
// by a trusted adapter configured with the testnet escrow and token addresses.
type ConfirmedEscrowEvent struct {
 Funding EscrowFunding
 Identity EscrowEventIdentity
 Confirmation EscrowConfirmation
}

// EscrowEventSource supplies a bounded batch of confirmed events in chain order.
// A source must not advance its durable cursor until the batch is acknowledged.
type EscrowEventSource interface {
 PendingEscrowEvents(context.Context, int) ([]ConfirmedEscrowEvent, error)
 AcknowledgeEscrowEvent(context.Context, EscrowEventIdentity) error
}

// PollEscrowPayments records confirmed events before acknowledging them.
// A failed acknowledgement can safely replay an already committed event.
func PollEscrowPayments(ctx context.Context, db *sql.DB, source EscrowEventSource, minimum uint64, limit int) (int, error) {
 if db == nil || source == nil || minimum == 0 || limit < 1 || limit > 1000 {
  return 0, errors.New("invalid escrow polling configuration")
 }
 events, err := source.PendingEscrowEvents(ctx, limit)
 if err != nil { return 0, fmt.Errorf("fetch escrow events: %w", err) }
 if len(events) > limit { return 0, errors.New("escrow batch exceeds limit") }
 processed := 0
 for _, event := range events {
  if err := ctx.Err(); err != nil { return processed, err }
  if err := RecordConfirmedEscrowPayment(ctx, db, event.Funding, event.Identity, event.Confirmation, minimum); err != nil {
   return processed, fmt.Errorf("record escrow event: %w", err)
  }
  if err := source.AcknowledgeEscrowEvent(ctx, event.Identity); err != nil {
   return processed, fmt.Errorf("acknowledge escrow event: %w", err)
  }
  processed++
 }
 return processed, nil
}
