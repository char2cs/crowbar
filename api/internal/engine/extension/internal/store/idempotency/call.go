package idempotency

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
)

func (s *Store) Call(
	ctx context.Context,
	key idempotency.Key,
	run Run,
) (
	[]byte,
	error,
) {
	recordKey := callNamespace + separator + key.String()
	flight := s.flights.DoChan(recordKey, func() (
		any,
		error,
	) {
		return s.finish(context.WithoutCancel(ctx), recordKey, run)
	})
	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("idempotency: wait %s: %w", recordKey, ctx.Err())
	case outcome := <-flight:
		result, _ := outcome.Val.([]byte)
		return result, outcome.Err
	}
}

func (s *Store) finish(
	ctx context.Context,
	recordKey string,
	run Run,
) (
	any,
	error,
) {
	record, err := s.live(ctx, recordKey)
	if err != nil {
		return nil, err
	}
	if record != nil {
		return record.Result, nil
	}
	result, err := run(ctx)
	if err != nil {
		return nil, err
	}
	if err = s.save(ctx, recordKey, "", result); err != nil {
		return nil, err
	}
	return result, nil
}
