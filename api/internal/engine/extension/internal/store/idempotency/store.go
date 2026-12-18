package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

const Retention = 24 * time.Hour

type Store interface {
	Call(
		ctx context.Context,
		key domain.IdempotencyKey,
		run Run,
	) (
		[]byte,
		error,
	)
	Replay(
		ctx context.Context,
		key WriteKey,
		args []byte,
	) (
		result []byte,
		found bool,
		err error,
	)
	Remember(
		ctx context.Context,
		key WriteKey,
		args []byte,
		result []byte,
	) error
}
type store struct {
	records port.Store[Record, string]
	clock   Clock
	flights singleflight.Group
}

func New(
	records port.Store[Record, string],
	clock Clock,
) Store {
	return &store{records: records, clock: clock}
}

func (s *store) Call(
	ctx context.Context,
	key domain.IdempotencyKey,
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

func (s *store) finish(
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

func (s *store) live(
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

func (s *store) save(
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

const divergedReason = "replay diverged"

func (s *store) Replay(
	ctx context.Context,
	key WriteKey,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	record, err := s.live(ctx, key.recordKey())
	if err != nil || record == nil {
		return nil, false, err
	}
	if record.Digest != digest(args) {
		return nil, false, fault.Invalid{Reason: divergedReason}
	}
	return record.Result, true, nil
}

func (s *store) Remember(
	ctx context.Context,
	key WriteKey,
	args []byte,
	result []byte,
) error {
	return s.save(ctx, key.recordKey(), digest(args), result)
}

func digest(
	args []byte,
) string {
	sum := sha256.Sum256(args)
	return hex.EncodeToString(sum[:])
}
