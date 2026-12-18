package chainwatch

import (
	"context"
	"errors"
	"time"
)

// RunEscrowScanService runs one worker serially until cancellation.
// The caller owns startup, shutdown and error reporting.
func RunEscrowScanService(ctx context.Context, worker EscrowScanWorker, interval time.Duration, report func(error)) error {
	if interval < time.Second || interval > time.Hour || report == nil || worker.Process == nil || worker.RPC == nil || worker.MinimumConfirmations == 0 {
		return errors.New("invalid escrow scan service configuration")
	}
	if err := worker.Cursor.Init(ctx); err != nil {
		return err
	}
	delay := interval
	const maxRetry = time.Hour
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, err := worker.RunBatch(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			report(err)
			if delay <= maxRetry/2 {
				delay *= 2
			} else {
				delay = maxRetry
			}
		} else {
			delay = interval
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
