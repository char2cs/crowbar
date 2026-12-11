package bus

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	buslog "github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/outbox"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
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
	fact port.Fact,
) error {
	return b.record(ctx, fact)
}

func (b *bridge) Dead(
	ctx context.Context,
	key partition.Key,
	fact event.Fact,
) error {
	return b.deadletters.Record(ctx, port.Letter{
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
	fact port.Fact,
) error {
	if err := b.log.Append(ctx, fact); err != nil {
		return fmt.Errorf("bus: record %s/%d: %w", fact.Source, fact.Seq, err)
	}
	b.live.Publish(fanout.Event{
		Source:  fact.Source,
		Seq:     fact.Seq,
		ID:      fact.ID,
		Name:    fact.Name,
		Payload: fact.Payload,
	})
	return nil
}
