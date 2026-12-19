package decoration

import (
	"errors"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
)

type Decorate interface {
	Set(target domaintarget.Target, name string, items []view.Decoration) error
	Clear(target domaintarget.Target, name string) error
}

type decorator struct {
	store surface.Client
}

func NewDecorate(imports Imports) Decorate {
	return decorator{store: surface.Client{Imports: imports}}
}

func (d decorator) Set(
	target domaintarget.Target,
	name string,
	items []view.Decoration,
) error {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	err = d.store.Set(encoded, name, encodeDecorations(items))
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindFull {
		return decorate.FullError{Target: target}
	}
	return err
}

func (d decorator) Clear(
	target domaintarget.Target,
	name string,
) error {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	return d.store.Clear(encoded, name)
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
		Text:    option.Of(badge.Text),
		Tone:    option.ToneOf(string(badge.Tone)),
		Tooltip: cm.None[string](),
		Compact: badge.Compact,
	}
}

func encodeChip(chip view.Chip) types.Chip {
	return types.Chip{
		Icon:     option.Of(chip.Icon),
		Segments: encodeSegments(chip.Segments),
		Tooltip:  option.Of(chip.Tooltip),
		Action:   option.Of(chip.Action),
	}
}

func encodeSegments(segments []view.Segment) cm.List[types.Segment] {
	encoded := make([]types.Segment, 0, len(segments))
	for _, segment := range segments {
		encoded = append(encoded, types.Segment{Text: segment.Text, Tone: option.ToneOf(string(segment.Tone)), Mono: segment.Mono})
	}
	return cm.ToList(encoded)
}
