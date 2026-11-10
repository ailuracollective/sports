package web

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

func (s *reservationStore) Renew(_ context.Context, key, owner string, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[key]
	return ok && record.State == cache.IdempotencyProcessing && record.Owner == owner, nil
}

