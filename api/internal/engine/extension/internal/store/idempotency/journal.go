package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

const Retention = 24 * time.Hour

type journal struct {
	records store.Keyed[Record, string]
	clock   Clock
	flights singleflight.Group
}

func newJournal(
	records store.Keyed[Record, string],
	clock Clock,
) *journal {
	return &journal{records: records, clock: clock}
}

func (s *journal) Call(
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

func (s *journal) finish(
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

func (s *journal) live(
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

func (s *journal) save(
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

func (s *journal) Replay(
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

func (s *journal) Remember(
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

func New(
	records store.Keyed[Record, string],
	clock Clock,
) Store {
	held := newJournal(records, clock)
	return Store{Ledger: held, Calls: held}
}
