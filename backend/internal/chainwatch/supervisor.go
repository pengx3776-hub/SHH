package chainwatch

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type ChainWorker struct {
	ChainID int64
	Scan func(context.Context) (bool, error)
}

// RunChains starts one polling worker per chain and waits for shutdown.
// Error callbacks are serialized; they must return promptly.
func RunChains(ctx context.Context, workers []ChainWorker, interval, maxBackoff time.Duration, onError func(int64, error)) error {
	if len(workers) == 0 || interval <= 0 || maxBackoff < interval || onError == nil {
		return errors.New("invalid chain supervisor configuration")
	}
	seen := make(map[int64]bool)
	for _, worker := range workers {
		if worker.ChainID <= 0 || worker.Scan == nil || seen[worker.ChainID] {
			return fmt.Errorf("invalid or duplicate chain worker: %d", worker.ChainID)
		}
		seen[worker.ChainID] = true
	}
	var wg sync.WaitGroup
	var reportMu sync.Mutex
	for _, worker := range workers {
		wg.Add(1)
		go func(w ChainWorker) {
			defer wg.Done()
			_ = RunScanner(ctx, w.Scan, interval, maxBackoff, func(err error) {
				reportMu.Lock()
				defer reportMu.Unlock()
				onError(w.ChainID, err)
			})
		}(worker)
	}
	wg.Wait()
	return ctx.Err()
}
