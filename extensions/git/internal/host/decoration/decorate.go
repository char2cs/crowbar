package decoration

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"go.bytecodealliance.org/cm"
)

type Decorate struct {
	store client
}

func NewDecorate(imports Imports) Decorate {
	return Decorate{store: client{imports: imports}}
}

func (d Decorate) Set(
	target target.Target,
	surface string,
	items []view.Decoration,
) error {
	encoded, err := encodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	err = d.store.set(encoded, surface, encodeDecorations(items))
	var failure guest.Error
	if errors.As(err, &failure) && failure.Kind == guest.KindFull {
		return decorate.FullError{Target: target}
	}
	return err
}

func (d Decorate) Clear(
	target target.Target,
	surface string,
) error {
	encoded, err := encodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	return d.store.clear(encoded, surface)
}

func encodeDecorations(items []view.Decoration) (encoded []types.Decoration) {
	encoded = make([]types.Decoration, 0, len(items))
	for _, item := range items {
		if item.Subtitle != nil {
			encoded = append(encoded, types.DecorationSubtitle(encodeSubtitle(*item.Subtitle)))
		}
		if item.Badge != nil {
			encoded = append(encoded, types.DecorationBadge(encodeBadge(*item.Badge)))
		}
		if item.Chip != nil {
			encoded = append(encoded, types.DecorationChip(encodeChip(*item.Chip)))
		}
	}
	return encoded
}

func encodeSubtitle(subtitle view.Subtitle) types.Subtitle {
	return types.Subtitle{Segments: encodeSegments(subtitle.Segments), Priority: subtitle.Priority}
}

func encodeBadge(badge view.Badge) types.Badge {
	return types.Badge{
		Icon:    cm.None[string](),
		Text:    optionOf(badge.Text),
		Tone:    toneOf(string(badge.Tone)),
		Tooltip: cm.None[string](),
		Compact: badge.Compact,
	}
}

func encodeChip(chip view.Chip) types.Chip {
	return types.Chip{
		Icon:     optionOf(chip.Icon),
		Segments: encodeSegments(chip.Segments),
		Tooltip:  optionOf(chip.Tooltip),
		Action:   optionOf(chip.Action),
	}
}

func encodeSegments(segments []view.Segment) cm.List[types.Segment] {
	encoded := make([]types.Segment, 0, len(segments))
	for _, segment := range segments {
		encoded = append(encoded, types.Segment{Text: segment.Text, Tone: toneOf(string(segment.Tone)), Mono: segment.Mono})
	}
	return cm.ToList(encoded)
}
