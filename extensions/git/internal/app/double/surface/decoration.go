package surface

import (
	"errors"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakepair "github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"go.bytecodealliance.org/cm"
)

type tdecorationOutcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]

func tdecorationEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if errors.As(err, &fault) && fault.Kind == fakefault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(err.Error())
}

func tdecorationSettled(err error) tdecorationOutcome {
	if err == nil {
		return cm.OK[tdecorationOutcome](struct{}{})
	}
	return cm.Err[tdecorationOutcome](tdecorationEncodeFault(err))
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

func tdecorationFakeOf(item types.Decoration) fakedecoration.Decoration {
	switch {
	case item.Subtitle() != nil:
		return fakedecoration.Decoration{Subtitle: &view.Subtitle{Segments: tdecorationSegmentsOf(item.Subtitle().Segments), Priority: item.Subtitle().Priority}}
	case item.Badge() != nil:
		badge := item.Badge()
		return fakedecoration.Decoration{Badge: &fakedecoration.Badge{Icon: badge.Icon.Some(), Text: badge.Text.Some(), Tone: badge.Tone.String(), Tooltip: badge.Tooltip.Some(), Lead: badge.Lead, Compact: badge.Compact}}
	case item.Chip() != nil:
		chip := item.Chip()
		return fakedecoration.Decoration{Chip: &fakedecoration.Chip{Icon: chip.Icon.Some(), Segments: tdecorationSegmentsOf(chip.Segments), Tooltip: chip.Tooltip.Some(), Action: chip.Action.Some()}}
	case item.Notice() != nil:
		notice := item.Notice()
		return fakedecoration.Decoration{Notice: &view.Notice{Text: notice.Text, Tone: notice.Tone.String(), Action: notice.Action.Some(), TurnID: notice.TurnID.Some(), Params: tdecorationPairsOf(notice.Params)}}
	}
	var states []fakedecoration.ActionState
	for _, state := range item.Actions().Slice() {
		states = append(states, fakedecoration.ActionState{ID: state.ID, Enabled: state.Enabled, Checked: state.Checked.Some(), Label: state.Label.Some(), Tooltip: state.Tooltip.Some(), Params: tdecorationPairsOf(state.Params)})
	}
	return fakedecoration.Decoration{Actions: states}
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

func tdecorationWireOf(item fakedecoration.Decoration) types.Decoration {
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

func DecorationTable(source *fakedecoration.Decorations) decoration.Imports {
	return decoration.Imports{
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
		) tdecorationOutcome {
			var mapped []fakedecoration.Decoration
			for _, item := range items.Slice() {
				mapped = append(mapped, tdecorationFakeOf(item))
			}
			return tdecorationSettled(source.Set(tdecorationTargetOf(target), surface, mapped))
		},
		Clear: func(
			target witdecorations.Target,
			surface string,
		) tdecorationOutcome {
			return tdecorationSettled(source.Clear(tdecorationTargetOf(target), surface))
		},
	}
}
