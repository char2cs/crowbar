package decoration_test

import (
	"errors"
	"reflect"
	"testing"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"go.bytecodealliance.org/cm"
)

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func pointerTo[T any](value T) *T {
	return &value
}

func encodeFault(err error) types.Error {
	var fault fake.Error
	if errors.As(err, &fault) && fault.Kind == fake.KindFull {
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

func targetOf(target witdecorations.Target) fake.Target {
	switch {
	case target.Folder() != nil:
		return fake.Target{Kind: fake.TargetFolder, ID: *target.Folder()}
	case target.Thread() != nil:
		return fake.Target{Kind: fake.TargetThread, ID: *target.Thread()}
	case target.Space() != nil:
		return fake.Target{Kind: fake.TargetSpace, ID: *target.Space()}
	}
	file := target.File()
	return fake.Target{Kind: fake.TargetFile, ID: file[0], Path: file[1]}
}

func segmentsOf(segments cm.List[types.Segment]) (mapped []fake.Segment) {
	for _, segment := range segments.Slice() {
		mapped = append(mapped, fake.Segment{Text: segment.Text, Tone: segment.Tone.String(), Mono: segment.Mono})
	}
	return mapped
}

func pairsOf(params cm.List[[2]string]) (mapped []fake.Pair) {
	for _, param := range params.Slice() {
		mapped = append(mapped, fake.Pair{Key: param[0], Value: param[1]})
	}
	return mapped
}

func fakeOf(item types.Decoration) fake.Decoration {
	switch {
	case item.Subtitle() != nil:
		return fake.Decoration{Subtitle: &fake.Subtitle{Segments: segmentsOf(item.Subtitle().Segments), Priority: item.Subtitle().Priority}}
	case item.Badge() != nil:
		badge := item.Badge()
		return fake.Decoration{Badge: &fake.Badge{Icon: badge.Icon.Some(), Text: badge.Text.Some(), Tone: badge.Tone.String(), Tooltip: badge.Tooltip.Some(), Lead: badge.Lead, Compact: badge.Compact}}
	case item.Chip() != nil:
		chip := item.Chip()
		return fake.Decoration{Chip: &fake.Chip{Icon: chip.Icon.Some(), Segments: segmentsOf(chip.Segments), Tooltip: chip.Tooltip.Some(), Action: chip.Action.Some()}}
	case item.Notice() != nil:
		notice := item.Notice()
		return fake.Decoration{Notice: &fake.Notice{Text: notice.Text, Tone: notice.Tone.String(), Action: notice.Action.Some(), TurnID: notice.TurnID.Some(), Params: pairsOf(notice.Params)}}
	}
	var states []fake.ActionState
	for _, state := range item.Actions().Slice() {
		states = append(states, fake.ActionState{ID: state.ID, Enabled: state.Enabled, Checked: state.Checked.Some(), Label: state.Label.Some(), Tooltip: state.Tooltip.Some(), Params: pairsOf(state.Params)})
	}
	return fake.Decoration{Actions: states}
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

func wireSegments(segments []fake.Segment) cm.List[types.Segment] {
	var mapped []types.Segment
	for _, segment := range segments {
		mapped = append(mapped, types.Segment{Text: segment.Text, Tone: toneNamed(segment.Tone), Mono: segment.Mono})
	}
	return cm.ToList(mapped)
}

func wirePairs(pairs []fake.Pair) cm.List[[2]string] {
	var mapped [][2]string
	for _, pair := range pairs {
		mapped = append(mapped, [2]string{pair.Key, pair.Value})
	}
	return cm.ToList(mapped)
}

func wireOf(item fake.Decoration) types.Decoration {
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

func tableOf(source *fake.Decorations) decoration.Imports {
	return decoration.Imports{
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
			var mapped []fake.Decoration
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

func TestDecorateSetExpressesSubtitleBadgeAndChip(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	decorations := decoration.NewDecorate(tableOf(source))
	text := "M"
	icon := "git-pull-request"
	action := "git.openReview"
	items := []view.Decoration{
		{Subtitle: &view.Subtitle{Segments: []view.Segment{{Text: "+3", Tone: view.TonePositive, Mono: true}}, Priority: 2}},
		{Badge: &view.Badge{Text: &text, Tone: view.ToneWarning, Compact: true}},
		{Chip: &view.Chip{Icon: &icon, Segments: []view.Segment{{Text: "-1", Tone: view.ToneNegative}}, Action: &action}},
	}
	target := target.Target{Kind: target.TargetFolder, ID: "folder-1"}
	requireEqual(t, decorations.Set(target, "row.subtitle", items), nil)
	requireEqual(t, source.Get(fake.Target{Kind: fake.TargetFolder, ID: "folder-1"}, "row.subtitle"), []fake.Decoration{
		{Subtitle: &fake.Subtitle{Segments: []fake.Segment{{Text: "+3", Tone: "positive", Mono: true}}, Priority: 2}},
		{Badge: &fake.Badge{Text: &text, Tone: "warning", Compact: true}},
		{Chip: &fake.Chip{Icon: &icon, Segments: []fake.Segment{{Text: "-1", Tone: "negative"}}, Action: &action}},
	})
}

func TestDecorateFullResultMapsToFullError(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFull, "cap"), 1)
	decorations := decoration.NewDecorate(tableOf(fake.NewDecorations(faults)))
	target := target.Target{Kind: target.TargetFile, ID: "space-1", Path: "a.go"}
	err := decorations.Set(target, "row.badges", nil)
	var full decorate.FullError
	requireEqual(t, errors.As(err, &full), true)
	requireEqual(t, full.Target, target)
}
