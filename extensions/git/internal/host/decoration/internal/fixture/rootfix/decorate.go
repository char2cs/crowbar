package rootfix

import (
	"errors"
	"reflect"
	"testing"

	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainpair "github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]

func RequireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func PointerTo[T any](value T) *T {
	return &value
}

func encodeFault(err error) types.Error {
	var fault domainfault.Error
	if errors.As(err, &fault) && fault.Kind == domainfault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func settled(err error) outcome {
	if err == nil {
		return cm.OK[outcome](struct{}{})
	}
	return cm.Err[outcome](encodeFault(err))
}

func targetOf(target witdecorations.Target) view.Target {
	switch {
	case target.Folder() != nil:
		return view.Target{Kind: view.TargetFolder, ID: *target.Folder()}
	case target.Thread() != nil:
		return view.Target{Kind: view.TargetThread, ID: *target.Thread()}
	case target.Space() != nil:
		return view.Target{Kind: view.TargetSpace, ID: *target.Space()}
	}
	file := target.File()
	return view.Target{Kind: view.TargetFile, ID: file[0], Path: file[1]}
}

func segmentsOf(segments cm.List[types.Segment]) (mapped []view.Segment) {
	for _, segment := range segments.Slice() {
		mapped = append(mapped, view.Segment{Text: segment.Text, Tone: segment.Tone.String(), Mono: segment.Mono})
	}
	return mapped
}

func pairsOf(params cm.List[[2]string]) (mapped []domainpair.Pair) {
	for _, param := range params.Slice() {
		mapped = append(mapped, domainpair.Pair{Key: param[0], Value: param[1]})
	}
	return mapped
}

func fakeOf(item types.Decoration) decoration.Decoration {
	switch {
	case item.Subtitle() != nil:
		return decoration.Decoration{Subtitle: &view.Subtitle{Segments: segmentsOf(item.Subtitle().Segments), Priority: item.Subtitle().Priority}}
	case item.Badge() != nil:
		badge := item.Badge()
		return decoration.Decoration{Badge: &decoration.Badge{Icon: badge.Icon.Some(), Text: badge.Text.Some(), Tone: badge.Tone.String(), Tooltip: badge.Tooltip.Some(), Lead: badge.Lead, Compact: badge.Compact}}
	case item.Chip() != nil:
		chip := item.Chip()
		return decoration.Decoration{Chip: &decoration.Chip{Icon: chip.Icon.Some(), Segments: segmentsOf(chip.Segments), Tooltip: chip.Tooltip.Some(), Action: chip.Action.Some()}}
	case item.Notice() != nil:
		notice := item.Notice()
		return decoration.Decoration{Notice: &view.Notice{Text: notice.Text, Tone: notice.Tone.String(), Action: notice.Action.Some(), TurnID: notice.TurnID.Some(), Params: pairsOf(notice.Params)}}
	}
	var states []decoration.ActionState
	for _, state := range item.Actions().Slice() {
		states = append(states, decoration.ActionState{ID: state.ID, Enabled: state.Enabled, Checked: state.Checked.Some(), Label: state.Label.Some(), Tooltip: state.Tooltip.Some(), Params: pairsOf(state.Params)})
	}
	return decoration.Decoration{Actions: states}
}

func toneNamed(name string) types.Tone {
	for tone := types.ToneNeutral; tone <= types.ToneAccent; tone++ {
		if tone.String() == name {
			return tone
		}
	}
	return types.ToneNeutral
}

func optionOf(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func wireSegments(segments []view.Segment) cm.List[types.Segment] {
	var mapped []types.Segment
	for _, segment := range segments {
		mapped = append(mapped, types.Segment{Text: segment.Text, Tone: toneNamed(segment.Tone), Mono: segment.Mono})
	}
	return cm.ToList(mapped)
}

func wirePairs(pairs []domainpair.Pair) cm.List[[2]string] {
	var mapped [][2]string
	for _, pair := range pairs {
		mapped = append(mapped, [2]string{pair.Key, pair.Value})
	}
	return cm.ToList(mapped)
}

func wireOf(item decoration.Decoration) types.Decoration {
	switch {
	case item.Chip != nil:
		chip := item.Chip
		return types.DecorationChip(types.Chip{Icon: optionOf(chip.Icon), Segments: wireSegments(chip.Segments), Tooltip: optionOf(chip.Tooltip), Action: optionOf(chip.Action)})
	case item.Notice != nil:
		notice := item.Notice
		return types.DecorationNotice(types.Notice{Text: notice.Text, Tone: toneNamed(notice.Tone), Action: optionOf(notice.Action), TurnID: optionOf(notice.TurnID), Params: wirePairs(notice.Params)})
	case item.Badge != nil:
		badge := item.Badge
		return types.DecorationBadge(types.Badge{Icon: optionOf(badge.Icon), Text: optionOf(badge.Text), Tone: toneNamed(badge.Tone), Tooltip: optionOf(badge.Tooltip), Lead: badge.Lead, Compact: badge.Compact})
	}
	var states []types.ActionState
	for _, state := range item.Actions {
		states = append(states, types.ActionState{ID: state.ID, Enabled: state.Enabled, Checked: cm.None[bool](), Label: optionOf(state.Label), Tooltip: optionOf(state.Tooltip), Params: wirePairs(state.Params)})
	}
	return types.DecorationActions(cm.ToList(states))
}

func TableOf(source *decoration.Decorations) surface.Imports {
	return surface.Imports{
		Get: func(
			target witdecorations.Target,
			surface string,
		) cm.List[witdecorations.Decoration] {
			var items []types.Decoration
			for _, item := range source.Get(targetOf(target), surface) {
				items = append(items, wireOf(item))
			}
			return cm.ToList(items)
		},
		Set: func(
			target witdecorations.Target,
			surface string,
			items cm.List[witdecorations.Decoration],
		) outcome {
			var mapped []decoration.Decoration
			for _, item := range items.Slice() {
				mapped = append(mapped, fakeOf(item))
			}
			return settled(source.Set(targetOf(target), surface, mapped))
		},
		Clear: func(
			target witdecorations.Target,
			surface string,
		) outcome {
			return settled(source.Clear(targetOf(target), surface))
		},
	}
}
