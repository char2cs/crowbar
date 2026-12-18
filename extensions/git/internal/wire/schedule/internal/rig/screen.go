package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type screen struct {
	host *fake.Host
}

func (s screen) Set(
	target decorate.Target,
	surface string,
	items []decorate.Decoration,
) error {
	var shown []fake.Decoration
	for _, item := range items {
		if item.Chip != nil {
			shown = append(shown, fake.Decoration{Chip: chipOf(*item.Chip)})
		}
	}
	return s.host.Decorations.Set(fakeTargetOf(target.Kind, target.ID, target.Path), surface, shown)
}

func (s screen) Clear(
	target decorate.Target,
	surface string,
) error {
	return s.host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}

func chipOf(chip decorate.Chip) (shown *fake.Chip) {
	shown = &fake.Chip{Icon: chip.Icon, Tooltip: chip.Tooltip, Action: chip.Action}
	for _, segment := range chip.Segments {
		shown.Segments = append(shown.Segments, fake.Segment{Text: segment.Text, Tone: string(segment.Tone), Mono: segment.Mono})
	}
	return shown
}

func fakeTargetOf[K ~string](
	kind K,
	id string,
	path string,
) fake.Target {
	return fake.Target{Kind: fake.TargetKind(kind), ID: id, Path: path}
}
