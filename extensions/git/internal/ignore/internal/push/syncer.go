package push

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/collect"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
)

type Pusher interface {
	Sync(
		space string,
		checkout listing.Checkout,
	) error
}

type syncer struct {
	deps    Deps
	pushed  map[slot][]string
	flagged map[slot]struct{}
}

func New(deps Deps) Pusher {
	return &syncer{deps: deps, pushed: map[slot][]string{}, flagged: map[slot]struct{}{}}
}

func (s *syncer) Sync(
	space string,
	checkout listing.Checkout,
) error {
	patterns, err := collect.Collect(s.deps.Files, checkout)
	if err != nil {
		return fmt.Errorf("ignore: collect %s: %w", checkout.Root, err)
	}
	reason := collect.Overflow(patterns)
	if reason != "" {
		patterns, err = collect.Listed(s.deps.Runner, checkout.Root)
		if err != nil {
			return err
		}
		reason = collect.Overflow(patterns)
	}
	if reason != "" {
		return s.flag(space, checkout, reason)
	}
	return s.push(space, checkout, patterns)
}

func (s *syncer) push(
	space string,
	checkout listing.Checkout,
	patterns []string,
) error {
	at := slot{space: space, key: checkout.Key}
	if slices.Equal(s.pushed[at], patterns) {
		return s.unflag(space, checkout)
	}
	err := s.deps.Patterns.SetIgnorePatterns(space, checkout.Key, patterns)
	var refused fault.RefusedError
	if errors.As(err, &refused) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("ignore: push %s: %w", checkout.Key, err)
	}
	s.pushed[at] = slices.Clone(patterns)
	return s.unflag(space, checkout)
}

func (s *syncer) flag(
	space string,
	checkout listing.Checkout,
	reason string,
) error {
	badge := badge.Badge{Icon: badge.IconWarning, Tone: badge.ToneNegative, Tooltip: reason}
	if err := s.deps.Badges.Set(space, checkout.BadgeKey, badge); err != nil {
		return fmt.Errorf("ignore: badge %s: %w", checkout.BadgeKey, err)
	}
	s.flagged[slot{space: space, key: checkout.Key}] = struct{}{}
	return nil
}

func (s *syncer) unflag(
	space string,
	checkout listing.Checkout,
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
