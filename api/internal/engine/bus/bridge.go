package bus

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	buslog "github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/outbox"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
)

const (
	deadAfterAttempts = 5
	deadReason        = "failed every delivery attempt"
)

type bridge struct {
	log         *buslog.Log
	live        *fanout.Registry
	deadletters *deadletter.Deadletter
}

func (b *bridge) Decode(
	raw []byte,
) (
	header outbox.Header,
	err error,
) {
	fact, created, err := decodeFact(raw)
	if err != nil {
		return outbox.Header{}, err
	}
	return outbox.Header{ID: fact.ID, Name: string(fact.Name), Created: created}, nil
}

func (b *bridge) Append(
	ctx context.Context,
	facts ...journal.LogFact,
) error {
	return b.record(ctx, facts...)
}

func (b *bridge) Dead(
	ctx context.Context,
	key partition.Key,
	fact event.Fact,
) error {
	return b.deadletters.Record(ctx, event.Letter{
		Subscriber: key.Subscriber,
		Target:     key.Target,
		Source:     fact.Source,
		Seq:        fact.Seq,
		Name:       string(fact.Name),
		Payload:    fact.Payload,
		Reason:     deadReason,
		Attempts:   deadAfterAttempts,
	})
}

func (b *bridge) record(
	ctx context.Context,
	facts ...journal.LogFact,
) error {
	if err := b.log.Append(ctx, facts...); err != nil {
		return fmt.Errorf("bus: record: %w", err)
	}
	for _, fact := range facts {
		b.live.Publish(fanout.Event{
			Source:  fact.Source,
			Seq:     fact.Seq,
			ID:      fact.ID,
			Name:    fact.Name,
			Payload: fact.Payload,
			Parsed:  parsedOnce(fact.Payload),
		})
	}
	return nil
}

func parsedOnce(
	raw []byte,
) func() (
	event.Fact,
	error,
) {
	return sync.OnceValues(func() (
		event.Fact,
		error,
	) {
		fact, _, err := decodeFact(raw)
		return fact, err
	})
}
