package host

import (
	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domainview "github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	domainviewx "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

type Screen struct {
	Host *fake.Host
}

func (s Screen) Set(
	target domaintarget.Target,
	surface string,
	items []domainview.Decoration,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		if item.Chip != nil {
			shown = append(shown, decoration.Decoration{Chip: chipOf(*item.Chip)})
		}
	}
	return s.Host.Decorations.Set(fakeTargetOf(target.Kind, target.ID, target.Path), surface, shown)
}

func (s Screen) Clear(
	target domaintarget.Target,
	surface string,
) error {
	return s.Host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}

func chipOf(chip domainview.Chip) (shown *decoration.Chip) {
	shown = &decoration.Chip{Icon: chip.Icon, Tooltip: chip.Tooltip, Action: chip.Action}
	for _, segment := range chip.Segments {
		shown.Segments = append(shown.Segments, domainviewx.Segment{Text: segment.Text, Tone: string(segment.Tone), Mono: segment.Mono})
	}
	return shown
}

func fakeTargetOf[K ~string](
	kind K,
	id string,
	path string,
) domainviewx.Target {
	return domainviewx.Target{Kind: domainviewx.TargetKind(kind), ID: id, Path: path}
}
