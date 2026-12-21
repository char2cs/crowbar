package decoration

import (
	"errors"
	"slices"

	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakepair "github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

type Fake struct {
	faults *fault.Fake
	stored map[decorationSlot][]Decoration
}

func (d *Fake) Get(
	target view.Target,
	surface string,
) []Decoration {
	return slices.Clone(d.stored[decorationSlot{target: target, surface: surface}])
}

func (d *Fake) Set(
	target view.Target,
	surface string,
	items []Decoration,
) error {
	if err := d.faults.Trip(fault.CallDecorationsSet); err != nil {
		return err
	}
	d.stored[decorationSlot{target: target, surface: surface}] = slices.Clone(items)
	return nil
}

func (d *Fake) Clear(
	target view.Target,
	surface string,
) error {
	if err := d.faults.Trip(fault.CallDecorationsClear); err != nil {
		return err
	}
	delete(d.stored, decorationSlot{target: target, surface: surface})
	return nil
}

func tdecorationEncodeFault(err error) types.Error {
	var failure fault.Error
	if errors.As(err, &failure) && failure.Kind == fault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func tdecorationSettled(err error) cm.Result[witdecorations.Error, struct{}, witdecorations.Error] {
	if err == nil {
		return cm.OK[cm.Result[witdecorations.Error, struct{}, witdecorations.Error]](struct{}{})
	}
	return cm.Err[cm.Result[witdecorations.Error, struct{}, witdecorations.Error]](tdecorationEncodeFault(err))
}

func tdecorationTargetOf(target witdecorations.Target) view.Target {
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

func tdecorationSegmentsOf(segments cm.List[types.Segment]) (mapped []view.Segment) {
	for _, segment := range segments.Slice() {
		mapped = append(mapped, view.Segment{Text: segment.Text, Tone: segment.Tone.String(), Mono: segment.Mono})
	}
	return mapped
}

func tdecorationPairsOf(params cm.List[[2]string]) (mapped []fakepair.Pair) {
	for _, param := range params.Slice() {
		mapped = append(mapped, fakepair.Pair{Key: param[0], Value: param[1]})
	}
	return mapped
}

func tdecorationFakeOf(item types.Decoration) Decoration {
	switch {
	case item.Subtitle() != nil:
		return Decoration{Subtitle: &view.Subtitle{Segments: tdecorationSegmentsOf(item.Subtitle().Segments), Priority: item.Subtitle().Priority}}
	case item.Badge() != nil:
		badge := item.Badge()
		return Decoration{Badge: &Badge{Icon: badge.Icon.Some(), Text: badge.Text.Some(), Tone: badge.Tone.String(), Tooltip: badge.Tooltip.Some(), Lead: badge.Lead, Compact: badge.Compact}}
	case item.Chip() != nil:
		chip := item.Chip()
		return Decoration{Chip: &Chip{Icon: chip.Icon.Some(), Segments: tdecorationSegmentsOf(chip.Segments), Tooltip: chip.Tooltip.Some(), Action: chip.Action.Some()}}
	case item.Notice() != nil:
		notice := item.Notice()
		return Decoration{Notice: &view.Notice{Text: notice.Text, Tone: notice.Tone.String(), Action: notice.Action.Some(), TurnID: notice.TurnID.Some(), Params: tdecorationPairsOf(notice.Params)}}
	}
	var states []ActionState
	for _, state := range item.Actions().Slice() {
		states = append(states, ActionState{ID: state.ID, Enabled: state.Enabled, Checked: state.Checked.Some(), Label: state.Label.Some(), Tooltip: state.Tooltip.Some(), Params: tdecorationPairsOf(state.Params)})
	}
	return Decoration{Actions: states}
}

func tdecorationToneNamed(name string) types.Tone {
	for tone := types.ToneNeutral; tone <= types.ToneAccent; tone++ {
		if tone.String() == name {
			return tone
		}
	}
	return types.ToneNeutral
}

func tdecorationOptionOf(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func tdecorationWireSegments(segments []view.Segment) cm.List[types.Segment] {
	var mapped []types.Segment
	for _, segment := range segments {
		mapped = append(mapped, types.Segment{Text: segment.Text, Tone: tdecorationToneNamed(segment.Tone), Mono: segment.Mono})
	}
	return cm.ToList(mapped)
}

func tdecorationWirePairs(pairs []fakepair.Pair) cm.List[[2]string] {
	var mapped [][2]string
	for _, pair := range pairs {
		mapped = append(mapped, [2]string{pair.Key, pair.Value})
	}
	return cm.ToList(mapped)
}

func tdecorationWireOf(item Decoration) types.Decoration {
	switch {
	case item.Chip != nil:
		chip := item.Chip
		return types.DecorationChip(types.Chip{Icon: tdecorationOptionOf(chip.Icon), Segments: tdecorationWireSegments(chip.Segments), Tooltip: tdecorationOptionOf(chip.Tooltip), Action: tdecorationOptionOf(chip.Action)})
	case item.Notice != nil:
		notice := item.Notice
		return types.DecorationNotice(types.Notice{Text: notice.Text, Tone: tdecorationToneNamed(notice.Tone), Action: tdecorationOptionOf(notice.Action), TurnID: tdecorationOptionOf(notice.TurnID), Params: tdecorationWirePairs(notice.Params)})
	case item.Badge != nil:
		badge := item.Badge
		return types.DecorationBadge(types.Badge{Icon: tdecorationOptionOf(badge.Icon), Text: tdecorationOptionOf(badge.Text), Tone: tdecorationToneNamed(badge.Tone), Tooltip: tdecorationOptionOf(badge.Tooltip), Lead: badge.Lead, Compact: badge.Compact})
	}
	var states []types.ActionState
	for _, state := range item.Actions {
		states = append(states, types.ActionState{ID: state.ID, Enabled: state.Enabled, Checked: cm.None[bool](), Label: tdecorationOptionOf(state.Label), Tooltip: tdecorationOptionOf(state.Tooltip), Params: tdecorationWirePairs(state.Params)})
	}
	return types.DecorationActions(cm.ToList(states))
}

func Table(source *Fake) surface.Imports {
	return surface.Imports{
		Get: func(
			target witdecorations.Target,
			surface string,
		) cm.List[witdecorations.Decoration] {
			var items []types.Decoration
			for _, item := range source.Get(tdecorationTargetOf(target), surface) {
				items = append(items, tdecorationWireOf(item))
			}
			return cm.ToList(items)
		},
		Set: func(
			target witdecorations.Target,
			surface string,
			items cm.List[witdecorations.Decoration],
		) cm.Result[witdecorations.Error, struct{}, witdecorations.Error] {
			var mapped []Decoration
			for _, item := range items.Slice() {
				mapped = append(mapped, tdecorationFakeOf(item))
			}
			return tdecorationSettled(source.Set(tdecorationTargetOf(target), surface, mapped))
		},
		Clear: func(
			target witdecorations.Target,
			surface string,
		) cm.Result[witdecorations.Error, struct{}, witdecorations.Error] {
			return tdecorationSettled(source.Clear(tdecorationTargetOf(target), surface))
		},
	}
}
