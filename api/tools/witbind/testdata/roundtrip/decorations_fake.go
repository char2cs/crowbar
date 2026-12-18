//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type decorationsFake struct{ v *Verifier }

func AllTones() []rttypes.Tone {
	return []rttypes.Tone{
		rttypes.ToneNeutral,
		rttypes.ToneMuted,
		rttypes.TonePositive,
		rttypes.ToneNegative,
		rttypes.ToneWarning,
		rttypes.ToneAccent,
	}
}

func decorationList() []rttypes.Decoration {
	return []rttypes.Decoration{
		rttypes.DecorationSubtitle{Value: rttypes.Subtitle{
			Segments: []rttypes.Segment{
				{Text: "a", Tone: rttypes.TonePositive, Mono: true},
				{Text: "b", Tone: rttypes.ToneMuted},
			},
			Priority: -5,
		}},
		rttypes.DecorationBadge{Value: rttypes.Badge{
			Icon:    ptr("i"),
			Tone:    rttypes.ToneNegative,
			Tooltip: ptr("tip"),
			Lead:    true,
		}},
		rttypes.DecorationChip{Value: rttypes.Chip{
			Segments: []rttypes.Segment{{Text: "c", Tone: rttypes.ToneNeutral}},
			Action:   ptr("act"),
		}},
		rttypes.DecorationNotice{Value: rttypes.Notice{
			Text:   "n",
			Tone:   rttypes.ToneWarning,
			TurnId: ptr("turn"),
			Params: []rtabi.Tuple2[string, string]{pair("p", "q")},
		}},
		rttypes.DecorationActions{Value: []rttypes.ActionState{
			{Id: "one", Enabled: true, Checked: ptr(false), Label: ptr("label"), Params: []rtabi.Tuple2[string, string]{}},
			{Id: "two", Params: []rtabi.Tuple2[string, string]{}},
		}},
	}
}

func (f decorationsFake) Get(
	_ context.Context,
	target rttypes.Target,
	surface string,
) (
	[]rttypes.Decoration,
	error,
) {
	f.v.matches("decorations.get", []any{target, surface}, []any{rttypes.TargetPanel{Value: "p"}, "surface"})
	return decorationList(), nil
}

func (f decorationsFake) Set(
	_ context.Context,
	target rttypes.Target,
	surface string,
	items []rttypes.Decoration,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	got := []any{target, surface, items}
	want := []any{rttypes.TargetFile{Value: pair("a", "b")}, "surface", decorationList()}
	return replyUnit(f.v, "decorations.set", got, want)
}

func (f decorationsFake) Clear(
	_ context.Context,
	target rttypes.Target,
	surface string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "decorations.clear", []any{target, surface}, []any{rttypes.TargetSpace{Value: "s"}, "surface"})
}
