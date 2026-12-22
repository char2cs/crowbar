package watching

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/port"
	"github.com/char2cs/crowbar/api/internal/domain/event"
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
	r.mu.Lock()
	defer r.mu.Unlock()
	spaces := r.bySpace()
	var failures []error
	for _, space := range slices.Sorted(maps.Keys(spaces)) {
		if chosen(space) {
			failures = append(failures, r.reissueSpace(ctx, space, spaces[space]))
		}
	}
	return errors.Join(failures...)
}

func (r *registry) bySpace() (
	spaces map[string][]Watch,
) {
	spaces = make(map[string][]Watch)
	for _, key := range slices.Sorted(maps.Keys(r.open)) {
		entry := r.open[key]
		spaces[entry.Space] = append(spaces[entry.Space], entry)
	}
	return spaces
}

func (r *registry) reissueSpace(
	ctx context.Context,
	space string,
	held []Watch,
) error {
	sources, err := r.folders.IgnoreSources(ctx, space)
	if err != nil {
		return fmt.Errorf("file access: ignore patterns of space %s: %w", space, err)
	}
	var failures []error
	for _, entry := range held {
		patterns := Patterns(entry.Root, sources)
		if slices.Equal(entry.Patterns, patterns) {
			continue
		}
		entry.Patterns = patterns
		failures = append(failures, r.issue(entry))
	}
	return errors.Join(failures...)
}
