package decorate

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

const (
	reviewAction    = "git.openReview"
	reviewTooltip   = "Review changes"
	routeSeparator  = "/"
	iconPullRequest = "git-pull-request"
	iconPullClosed  = "git-fork"
	iconPullMerged  = "git-merge"
	thousand        = 1000
	thousandSuffix  = "k"
)

func (s *decorator) Chips(
	checkout decoratecheckout.Checkout,
	threads []string,
) error {
	items := chipsOf(checkout)
	var failures []error
	for _, thread := range threads {
		failures = append(failures, s.set(threadTarget(thread), target.SurfaceChips, items))
	}
	return errors.Join(failures...)
}

func (s *decorator) Release(thread string) error {
	return s.clear(threadTarget(thread), target.SurfaceChips)
}

func threadTarget(thread string) target.Target {
	return target.Target{Kind: target.Thread, ID: thread}
}

func chipsOf(checkout decoratecheckout.Checkout) (items []view.Decoration) {
	if checkout.Place.Branch == "" {
		return nil
	}
	items = append(items, view.Decoration{Chip: routeChip(checkout.Place)})
	counted := checkout.Added > 0 || checkout.Deleted > 0
	if !counted && checkout.Pull == decoratecheckout.PullNone {
		return items
	}
	return append(items, view.Decoration{Chip: reviewChip(checkout)})
}

func routeChip(place decoratecheckout.Place) (chip *view.Chip) {
	route := routeOf(place)
	chip = &view.Chip{
		Segments: []view.Segment{{Text: route, Tone: view.ToneNeutral}},
		Tooltip:  &route,
	}
	if place.RepoIcon != "" {
		chip.Icon = &place.RepoIcon
	}
	return chip
}

func routeOf(place decoratecheckout.Place) string {
	parts := []string{place.Repo}
	if place.Parent != "" && place.Parent != place.Branch {
		parts = append(parts, place.Parent)
	}
	parts = append(parts, place.Branch)
	named := parts[:0]
	for _, part := range parts {
		if part != "" {
			named = append(named, part)
		}
	}
	return strings.Join(named, routeSeparator)
}

func reviewChip(checkout decoratecheckout.Checkout) (chip *view.Chip) {
	icon := pullIcon(checkout.Pull)
	tooltip := reviewTooltip
	action := reviewAction
	chip = &view.Chip{Icon: &icon, Tooltip: &tooltip, Action: &action}
	if checkout.Added > 0 {
		chip.Segments = append(chip.Segments, view.Segment{Text: "+" + shortCount(checkout.Added), Tone: view.TonePositive})
	}
	if checkout.Deleted > 0 {
		chip.Segments = append(chip.Segments, view.Segment{Text: "-" + shortCount(checkout.Deleted), Tone: view.ToneNegative})
	}
	return chip
}

func shortCount(n int) string {
	if n < thousand {
		return strconv.Itoa(n)
	}
	return strconv.Itoa((n+thousand/2)/thousand) + thousandSuffix
}

func pullIcon(pull decoratecheckout.Pull) string {
	switch pull {
	case decoratecheckout.PullClosed:
		return iconPullClosed
	case decoratecheckout.PullMerged:
		return iconPullMerged
	case decoratecheckout.PullNone, decoratecheckout.PullOpen:
	}
	return iconPullRequest
}

type decorator struct {
	deps Deps
}

func New(deps Deps) Service {
	return &decorator{deps: deps}
}

func (s *decorator) Refresh(
	checkout decoratecheckout.Checkout,
	threads []string,
) error {
	return errors.Join(
		s.pushSubtitle(checkout),
		s.pushBadges(checkout),
		s.Chips(checkout, threads),
	)
}

func (s *decorator) set(
	destination target.Target,
	surface string,
	items []view.Decoration,
) error {
	if len(items) == 0 {
		return s.clear(destination, surface)
	}
	if err := s.deps.Decorations.Set(destination, surface, items); err != nil {
		return fmt.Errorf("decorate: set %s %s: %w", surface, destination.ID, err)
	}
	return nil
}

func (s *decorator) clear(
	destination target.Target,
	surface string,
) error {
	if err := s.deps.Decorations.Clear(destination, surface); err != nil {
		return fmt.Errorf("decorate: clear %s %s: %w", surface, destination.ID, err)
	}
	return nil
}
