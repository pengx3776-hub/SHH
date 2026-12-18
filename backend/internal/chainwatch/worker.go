package chainwatch

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
)

// VerifiedPaymentDecoder must verify canonical block identity and decode
// the configured escrow ABI before returning a normalized payment.
type VerifiedPaymentDecoder func(context.Context, RPCLog, ScanConfig) (PaymentLog, error)

// ScanOnce processes at most one bounded range. Errors leave the cursor
// unchanged. The caller schedules retries and polling.
func ScanOnce(ctx context.Context, db *sql.DB, rpc RPCClient, cfg ScanConfig, start uint64, decode VerifiedPaymentDecoder) (bool, error) {
	if decode == nil || !strings.HasPrefix(cfg.ContractAddress, "0x") {
		return false, errors.New("invalid scanner configuration")
	}
	contract, err := hex.DecodeString(cfg.ContractAddress[2:])
	if err != nil || len(contract) != 20 {
		return false, errors.New("invalid escrow contract address")
	}
	from, err := LoadOrCreateCursor(ctx, db, cfg.ChainID, contract, start)
	if err != nil {
		return false, err
	}
	batch, err := rpc.ScanSafeLogs(ctx, cfg, from)
	if err != nil || !batch.Scanned {
		return false, err
	}
	events := make([]PaymentLog, 0, len(batch.Logs))
	for _, log := range batch.Logs {
		if err := rpc.VerifyCanonicalLog(ctx, log); err != nil {
			return false, err
		}
		event, err := decode(ctx, log, cfg)
		if err != nil {
			return false, err
		}
		events = append(events, event)
	}
	if err := CommitPaymentBatch(ctx, db, cfg.ChainID, contract, batch.FromBlock, batch.ToBlock, events, cfg.Confirmations); err != nil {
		return false, err
	}
	return true, nil
}
