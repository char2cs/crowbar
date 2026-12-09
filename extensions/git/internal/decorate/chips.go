package decorate

import (
	"errors"
	"strconv"
	"strings"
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

func (s *Service) Chips(
	checkout Checkout,
	threads []string,
) error {
	items := chipsOf(checkout)
	var failures []error
	for _, thread := range threads {
		failures = append(failures, s.set(threadTarget(thread), surfaceChips, items))
	}
	return errors.Join(failures...)
}

func (s *Service) Release(thread string) error {
	return s.clear(threadTarget(thread), surfaceChips)
}

func threadTarget(thread string) Target {
	return Target{Kind: TargetThread, ID: thread}
}

func chipsOf(checkout Checkout) (items []Decoration) {
	if checkout.Place.Branch == "" {
		return nil
	}
	items = append(items, Decoration{Chip: routeChip(checkout.Place)})
	counted := checkout.Added > 0 || checkout.Deleted > 0
	if !counted && checkout.Pull == PullNone {
		return items
	}
	return append(items, Decoration{Chip: reviewChip(checkout)})
}

func routeChip(place Place) (chip *Chip) {
	route := routeOf(place)
	chip = &Chip{
		Segments: []Segment{{Text: route, Tone: ToneNeutral}},
		Tooltip:  &route,
	}
	if place.RepoIcon != "" {
		chip.Icon = &place.RepoIcon
	}
	return chip
}

func routeOf(place Place) string {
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

func reviewChip(checkout Checkout) (chip *Chip) {
	icon := pullIcon(checkout.Pull)
	tooltip := reviewTooltip
	action := reviewAction
	chip = &Chip{Icon: &icon, Tooltip: &tooltip, Action: &action}
	if checkout.Added > 0 {
		chip.Segments = append(chip.Segments, Segment{Text: "+" + shortCount(checkout.Added), Tone: TonePositive})
	}
	if checkout.Deleted > 0 {
		chip.Segments = append(chip.Segments, Segment{Text: "-" + shortCount(checkout.Deleted), Tone: ToneNegative})
	}
	return chip
}

func shortCount(n int) string {
	if n < thousand {
		return strconv.Itoa(n)
	}
	return strconv.Itoa((n+thousand/2)/thousand) + thousandSuffix
}

func pullIcon(pull Pull) string {
	switch pull {
	case PullClosed:
		return iconPullClosed
	case PullMerged:
		return iconPullMerged
	default:
		return iconPullRequest
	}
}
