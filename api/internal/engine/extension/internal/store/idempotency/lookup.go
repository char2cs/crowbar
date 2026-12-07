package idempotency

import (
	"context"
	"fmt"
)

func (s *Store) live(
	ctx context.Context,
	key string,
) (
	record *Record,
	err error,
) {
	record, err = s.records.FindByKey(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("idempotency: find %s: %w", key, err)
	}
	if record == nil {
		return nil, nil
	}
	if record.ExpiresAt > s.clock.Now().UnixNano() {
		return record, nil
	}
	if err = s.records.Delete(ctx, key); err != nil {
		return nil, fmt.Errorf("idempotency: drop expired %s: %w", key, err)
	}
	return nil, nil
}

func (s *Store) save(
	ctx context.Context,
	key string,
	digest string,
	result []byte,
) error {
	record := Record{
		Key:       key,
		Digest:    digest,
		Result:    result,
		ExpiresAt: s.clock.Now().Add(Retention).UnixNano(),
	}
	if err := s.records.Save(ctx, record); err != nil {
		return fmt.Errorf("idempotency: save %s: %w", key, err)
	}
	return nil
}
