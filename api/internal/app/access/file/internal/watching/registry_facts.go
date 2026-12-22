package watching

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/port"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

func (r *registry) Start(
	ctx context.Context,
	bus port.Bus,
) error {
	if err := bus.Subscribe(ctx, r.subscriber, map[string]int64{}, r.onFact); err != nil {
		return fmt.Errorf("file access: subscribe %s: %w", r.subscriber, err)
	}
	return nil
}

func (r *registry) onFact(
	ctx context.Context,
	fact event.Fact,
) error {
	react, known := r.reactions[fact.Name]
	if !known {
		return nil
	}
	return react(ctx, fact)
}

func (r *registry) reissueInSpace(
	ctx context.Context,
	fact event.Fact,
) error {
	return r.reissue(ctx, func(space string) bool { return space == fact.Space })
}

func (r *registry) reissueEverywhere(
	ctx context.Context,
	_ event.Fact,
) error {
	return r.reissue(ctx, func(string) bool { return true })
}

func (r *registry) reissue(
	ctx context.Context,
	chosen func(space string) bool,
) error {
	r.reissuing.Lock()
	defer r.reissuing.Unlock()
	spaces := r.keysBySpace()
	var failures []error
	for _, space := range slices.Sorted(maps.Keys(spaces)) {
		if chosen(space) {
			failures = append(failures, r.reissueSpace(ctx, space, spaces[space]))
		}
	}
	return errors.Join(failures...)
}

func (r *registry) keysBySpace() (
	spaces map[string][]string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	spaces = make(map[string][]string)
	for _, key := range slices.Sorted(maps.Keys(r.open)) {
		space := r.open[key].Space
		spaces[space] = append(spaces[space], key)
	}
	return spaces
}

func (r *registry) reissueSpace(
	ctx context.Context,
	space string,
	keys []string,
) error {
	sources, err := r.folders.IgnoreSources(ctx, space)
	if err != nil {
		return fmt.Errorf("file access: ignore patterns of space %s: %w", space, err)
	}
	var failures []error
	for _, key := range keys {
		failures = append(failures, r.refresh(key, space, sources))
	}
	return errors.Join(failures...)
}

func (r *registry) refresh(
	key string,
	space string,
	sources []ignore.Source,
) error {
	r.turns.take(key)
	defer r.turns.give(key)
	entry, open := r.held(key)
	if !open || entry.Space != space {
		return nil
	}
	patterns := Patterns(entry.Root, sources)
	if !entry.Failed && slices.Equal(entry.Patterns, patterns) {
		return nil
	}
	err := r.issue(Watch{Key: key, Root: entry.Root, Space: space, Patterns: patterns})
	if err != nil {
		entry.Failed = true
		r.keep(entry)
	}
	return err
}

func (r *registry) held(
	key string,
) (
	entry Watch,
	open bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, open = r.open[key]
	return entry, open
}
