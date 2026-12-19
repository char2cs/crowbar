package outbox

import (
	"context"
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
	for _, name := range slices.Sorted(maps.Keys(r.sources)) {
		if err := r.drainSource(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

func (r *Relay) drainSource(
	ctx context.Context,
	name string,
) error {
	source := r.sources[name]
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("outbox: drain %s: %w", name, err)
		}
		entries, err := source.ReadFrom(ctx, r.offsets[name], pageLimit)
		if err != nil {
			return fmt.Errorf("outbox: drain %s: read: %w", name, err)
		}
		if len(entries) == 0 {
			return nil
		}
		if err := r.relayPage(ctx, name, source, entries); err != nil {
			return err
		}
	}
}

func (r *Relay) relayPage(
	ctx context.Context,
	name string,
	source port.Source,
	entries []journal.Entry,
) error {
	for _, entry := range entries {
		if err := r.relayEntry(ctx, name, entry); err != nil {
			return err
		}
		r.offsets[name] = entry.Seq
	}
	if err := source.Trim(ctx, r.offsets[name]); err != nil {
		return fmt.Errorf("outbox: drain %s: trim: %w", name, err)
	}
	return nil
}

func (r *Relay) relayEntry(
	ctx context.Context,
	name string,
	entry journal.Entry,
) error {
	header, err := r.decoder.Decode(entry.Fact)
	if err != nil {
		return fmt.Errorf("outbox: drain %s/%d: decode: %w", name, entry.Seq, err)
	}
	fact := journal.LogFact{
		Source:  name,
		Seq:     entry.Seq,
		ID:      header.ID,
		Name:    header.Name,
		Payload: entry.Fact,
		Created: header.Created,
	}
	if err := r.log.Append(ctx, fact); err != nil {
		return fmt.Errorf("outbox: drain %s/%d: append: %w", name, entry.Seq, err)
	}
	return nil
}
