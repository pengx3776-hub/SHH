package chainwatch

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// NewEscrowPaymentWorker connects the scan checkpoint to PostgreSQL funding.
// decode must implement the deployed escrow contract ABI and reject malformed logs.
func NewEscrowPaymentWorker(db *sql.DB, rpc EscrowScanRPC, contract common.Address, topic common.Hash, initial, minimum uint64, decode func(types.Log) (EscrowFunding, error)) (EscrowScanWorker, error) {
	if db == nil || rpc == nil || decode == nil || contract == (common.Address{}) || topic == (common.Hash{}) || minimum == 0 {
		return EscrowScanWorker{}, errors.New("invalid escrow payment worker configuration")
	}
	return EscrowScanWorker{
		RPC: rpc,
		Cursor: EscrowScanCursor{DB: db},
		Contract: contract,
		Topic: topic,
		InitialBlock: initial,
		MinimumConfirmations: minimum,
		Process: func(ctx context.Context, observed types.Log) error {
			canonical, confirmation, err := VerifyRPCReceiptLog(ctx, rpc, observed, contract, minimum)
			if err != nil {
				return err
			}
			if len(canonical.Topics) == 0 || canonical.Topics[0] != topic {
				return errors.New("unexpected escrow payment topic")
			}
			funding, err := decode(canonical)
			if err != nil {
				return err
			}
			identity := EscrowEventIdentity{
				ChainID: 97,
				TransactionHash: canonical.TxHash,
			}
			// Reject indices outside the database-supported range before conversion.
			if canonical.Index > 2147483647 {
				return errors.New("escrow log index exceeds database range")
			}
			// Use an untyped-independent conversion through the identity's
			// constructor field type (uint64).
			identity.LogIndex = uint64(canonical.Index)
			return RecordConfirmedEscrowPayment(ctx, db, funding, identity, confirmation, minimum)
		},
	}, nil
}
