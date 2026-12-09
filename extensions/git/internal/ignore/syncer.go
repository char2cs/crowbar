package ignore

import (
	"errors"
	"fmt"
	"slices"
)

type Syncer struct {
	deps    Deps
	pushed  map[slot][]string
	flagged map[slot]struct{}
}

func New(deps Deps) *Syncer {
	return &Syncer{deps: deps, pushed: map[slot][]string{}, flagged: map[slot]struct{}{}}
}

func (s *Syncer) Sync(
	space string,
	checkout Checkout,
) error {
	patterns, err := collect(s.deps.Files, checkout)
	if err != nil {
		return fmt.Errorf("ignore: collect %s: %w", checkout.Root, err)
	}
	reason, over := overflow(patterns)
	if over {
		patterns, err = listed(s.deps.Runner, checkout.Root)
		if err != nil {
			return err
		}
		reason, over = overflow(patterns)
	}
	if over {
		return s.flag(space, checkout, reason)
	}
	return s.push(space, checkout, patterns)
}

func (s *Syncer) push(
	space string,
	checkout Checkout,
	patterns []string,
) error {
	at := slot{space: space, key: checkout.Key}
	if slices.Equal(s.pushed[at], patterns) {
		return s.unflag(space, checkout)
	}
	err := s.deps.Patterns.SetIgnorePatterns(space, checkout.Key, patterns)
	var refused RefusedError
	if errors.As(err, &refused) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("ignore: push %s: %w", checkout.Key, err)
	}
	s.pushed[at] = slices.Clone(patterns)
	return s.unflag(space, checkout)
}

func (s *Syncer) flag(
	space string,
	checkout Checkout,
	reason string,
) error {
	badge := Badge{Icon: IconWarning, Tone: ToneNegative, Tooltip: reason}
	if err := s.deps.Badges.Set(space, checkout.BadgeKey, badge); err != nil {
		return fmt.Errorf("ignore: badge %s: %w", checkout.BadgeKey, err)
	}
	s.flagged[slot{space: space, key: checkout.Key}] = struct{}{}
	return nil
}

func (s *Syncer) unflag(
	space string,
	checkout Checkout,
) error {
	at := slot{space: space, key: checkout.Key}
	if _, found := s.flagged[at]; !found {
		return nil
	}
	if err := s.deps.Badges.Clear(space, checkout.BadgeKey); err != nil {
		return fmt.Errorf("ignore: clear badge %s: %w", checkout.BadgeKey, err)
	}
	delete(s.flagged, at)
	return nil
}
