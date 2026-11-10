package idempotency

import (
	"context"
	"sync"
	"time"
)

// runWithLease renews an owned reservation while protected work is running.
// The heartbeat stops before completion so it cannot extend a completed record.
func (s *Service) runWithLease(ctx context.Context, request Request, operation Operation, key, owner string) (Result, error) {
	interval := s.leaseTTL / 3
	if interval < time.Millisecond {
		interval = time.Millisecond
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				renewCtx, cancel := context.WithTimeout(context.Background(), interval)
				renewed, err := s.reservations.Renew(renewCtx, key, owner, s.leaseTTL)
				cancel()
				if err != nil {
					s.logger.Warn().Err(err).Msg("idempotency: lease renewal failed")
				} else if !renewed {
					s.logger.Warn().Msg("idempotency: lease ownership lost")
					return
				}
			}
		}
	}()
	defer func() {
		once.Do(func() { close(stop) })
		<-done
	}()
	return s.run(ctx, request, operation, key, owner)
}

