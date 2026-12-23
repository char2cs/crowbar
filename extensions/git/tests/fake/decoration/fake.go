package decoration

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type Fake struct {
	faults *fault.Fake
	stored map[decorationSlot][]Decoration
}

func (d *Fake) Get(
	target view.Target,
	screen string,
) []Decoration {
	return slices.Clone(d.stored[decorationSlot{target: target, surface: screen}])
}

func (d *Fake) Set(
	target view.Target,
	screen string,
	items []Decoration,
) error {
	if err := d.faults.Trip(fault.CallDecorationsSet); err != nil {
		return err
	}
	d.stored[decorationSlot{target: target, surface: screen}] = slices.Clone(items)
	return nil
}

func (d *Fake) Clear(
	target view.Target,
	screen string,
) error {
	if err := d.faults.Trip(fault.CallDecorationsClear); err != nil {
		return err
	}
	delete(d.stored, decorationSlot{target: target, surface: screen})
	return nil
}

func settled(err error) cm.Result[witdecorations.Error, struct{}, witdecorations.Error] {
	if err == nil {
		return cm.OK[cm.Result[witdecorations.Error, struct{}, witdecorations.Error]](struct{}{})
	}
	return cm.Err[cm.Result[witdecorations.Error, struct{}, witdecorations.Error]](fault.Wire(err))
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

func pairsOf(params cm.List[[2]string]) (mapped []view.Pair) {
	for _, param := range params.Slice() {
		mapped = append(mapped, view.Pair{Key: param[0], Value: param[1]})
	}
	return mapped
}

func fakeOf(item types.Decoration) Decoration {
	switch {
	case item.Subtitle() != nil:
		return Decoration{Subtitle: &view.Subtitle{Segments: segmentsOf(item.Subtitle().Segments), Priority: item.Subtitle().Priority}}
	case item.Badge() != nil:
		badge := item.Badge()
		return Decoration{Badge: &Badge{Icon: badge.Icon.Some(), Text: badge.Text.Some(), Tone: badge.Tone.String(), Tooltip: badge.Tooltip.Some(), Lead: badge.Lead, Compact: badge.Compact}}
	case item.Chip() != nil:
		chip := item.Chip()
		return Decoration{Chip: &Chip{Icon: chip.Icon.Some(), Segments: segmentsOf(chip.Segments), Tooltip: chip.Tooltip.Some(), Action: chip.Action.Some()}}
	case item.Notice() != nil:
		notice := item.Notice()
		return Decoration{Notice: &view.Notice{Text: notice.Text, Tone: notice.Tone.String(), Action: notice.Action.Some(), TurnID: notice.TurnID.Some(), Params: pairsOf(notice.Params)}}
	}
	var states []ActionState
	for _, state := range item.Actions().Slice() {
		states = append(states, ActionState{ID: state.ID, Enabled: state.Enabled, Checked: state.Checked.Some(), Label: state.Label.Some(), Tooltip: state.Tooltip.Some(), Params: pairsOf(state.Params)})
	}
	return Decoration{Actions: states}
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

func wirePairs(pairs []view.Pair) cm.List[[2]string] {
	var mapped [][2]string
	for _, pair := range pairs {
		mapped = append(mapped, [2]string{pair.Key, pair.Value})
	}
	return cm.ToList(mapped)
}

func wireOf(item Decoration) types.Decoration {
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

func Table(source *Fake) surface.Imports {
	return surface.Imports{
		Release: handover.Free,
		Get: func(
			target witdecorations.Target,
			screen string,
		) cm.List[witdecorations.Decoration] {
			var items []types.Decoration
			for _, item := range source.Get(targetOf(target), screen) {
				items = append(items, wireOf(item))
			}
			return cm.ToList(items)
		},
		Set: func(
			target witdecorations.Target,
			screen string,
			items cm.List[witdecorations.Decoration],
		) cm.Result[witdecorations.Error, struct{}, witdecorations.Error] {
			var mapped []Decoration
			for _, item := range items.Slice() {
				mapped = append(mapped, fakeOf(item))
			}
			return settled(source.Set(targetOf(target), screen, mapped))
		},
		Clear: func(
			target witdecorations.Target,
			screen string,
		) cm.Result[witdecorations.Error, struct{}, witdecorations.Error] {
			return settled(source.Clear(targetOf(target), screen))
		},
	}
}
