package outbox

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

const pageLimit = 500

type Relay struct {
	log     Log
	decoder Decoder
	sources map[string]port.Source

	mu      sync.Mutex
	offsets map[string]int64
}

func New(
	log Log,
	decoder Decoder,
	sources map[string]port.Source,
) *Relay {
	return &Relay{
		log:     log,
		decoder: decoder,
		sources: maps.Clone(sources),
		offsets: make(map[string]int64, len(sources)),
	}
}

func (r *Relay) Drain(
	ctx context.Context,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	pending := slices.Sorted(maps.Keys(r.sources))
	for len(pending) > 0 {
		more, err := r.drainRound(ctx, pending)
		if err != nil {
			return err
		}
		pending = more
	}
	return nil
}

func (r *Relay) drainRound(
	ctx context.Context,
	names []string,
) (
	more []string,
	err error,
) {
	for _, name := range names {
		relayed, err := r.drainPage(ctx, name)
		if err != nil {
			return nil, err
		}
		if relayed {
			more = append(more, name)
		}
	}
	return more, nil
}

func (r *Relay) drainPage(
	ctx context.Context,
	name string,
) (
	relayed bool,
	err error,
) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("outbox: drain %s: %w", name, err)
	}
	source := r.sources[name]
	entries, err := source.ReadFrom(ctx, r.offsets[name], pageLimit)
	if err != nil {
		return false, fmt.Errorf("outbox: drain %s: read: %w", name, err)
	}
	if len(entries) == 0 {
		return false, nil
	}
	return true, r.relayPage(ctx, name, source, entries)
}

func (r *Relay) relayPage(
	ctx context.Context,
	name string,
	source port.Source,
	entries []journal.Entry,
) error {
	facts, decodeErr := r.decode(name, entries)
	if len(facts) == 0 {
		return decodeErr
	}
	if err := r.log.Append(ctx, facts...); err != nil {
		return errors.Join(decodeErr, fmt.Errorf("outbox: drain %s/%d: append: %w", name, facts[0].Seq, err))
	}
	r.offsets[name] = facts[len(facts)-1].Seq
	if decodeErr != nil {
		return decodeErr
	}
	if err := source.Trim(ctx, r.offsets[name]); err != nil {
		return fmt.Errorf("outbox: drain %s: trim: %w", name, err)
	}
	return nil
}

func (r *Relay) decode(
	name string,
	entries []journal.Entry,
) (
	facts []journal.LogFact,
	err error,
) {
	facts = make([]journal.LogFact, 0, len(entries))
	for _, entry := range entries {
		header, err := r.decoder.Decode(entry.Fact)
		if err != nil {
			return facts, fmt.Errorf("outbox: drain %s/%d: decode: %w", name, entry.Seq, err)
		}
		facts = append(facts, journal.LogFact{
			Source:  name,
			Seq:     entry.Seq,
			ID:      header.ID,
			Name:    header.Name,
			Payload: entry.Fact,
			Created: header.Created,
		})
	}
	return facts, nil
}
