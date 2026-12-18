package chainwatch

import (
	"context"
	"errors"
	"time"
)

// RunScanner polls a single chain until cancellation. The supplied scan
// function must honor context cancellation and persist progress atomically.
// onError reports transient failures without exposing credentials.
func RunScanner(ctx context.Context, scan func(context.Context) (bool, error), interval, maxBackoff time.Duration, onError func(error)) error {
	if scan == nil || interval <= 0 || maxBackoff < interval || onError == nil {
		return errors.New("invalid scanner polling configuration")
	}
	backoff := interval
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		advanced, err := scan(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		delay := interval
		if err != nil {
			onError(err)
			delay = backoff
			if backoff > maxBackoff/2 {
				backoff = maxBackoff
			} else {
				backoff *= 2
			}
		} else {
			backoff = interval
			if advanced {
				continue
			}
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
