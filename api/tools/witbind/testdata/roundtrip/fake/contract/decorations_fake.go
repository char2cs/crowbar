//go:build roundtrip

package contract

import (
	"context"

	rtdecorations "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/decorations"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type decorationsFake struct{ v *verify.Verifier }

func NewDecorations(v *verify.Verifier) rtdecorations.Host {
	return decorationsFake{v: v}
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
			Icon:    verify.Ptr("i"),
			Tone:    rttypes.ToneNegative,
			Tooltip: verify.Ptr("tip"),
			Lead:    true,
		}},
		rttypes.DecorationChip{Value: rttypes.Chip{
			Segments: []rttypes.Segment{{Text: "c", Tone: rttypes.ToneNeutral}},
			Action:   verify.Ptr("act"),
		}},
		rttypes.DecorationNotice{Value: rttypes.Notice{
			Text:   "n",
			Tone:   rttypes.ToneWarning,
			TurnId: verify.Ptr("turn"),
			Params: []rtabi.Tuple2[string, string]{verify.Pair("p", "q")},
		}},
		rttypes.DecorationActions{Value: []rttypes.ActionState{
			{Id: "one", Enabled: true, Checked: verify.Ptr(false), Label: verify.Ptr("label"), Params: []rtabi.Tuple2[string, string]{}},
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
	f.v.Matches("decorations.get", []any{target, surface}, []any{rttypes.TargetPanel{Value: "p"}, "surface"})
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
	want := []any{rttypes.TargetFile{Value: verify.Pair("a", "b")}, "surface", decorationList()}
	return verify.ReplyUnit(f.v, "decorations.set", got, want)
}

func (f decorationsFake) Clear(
	_ context.Context,
	target rttypes.Target,
	surface string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "decorations.clear", []any{target, surface}, []any{rttypes.TargetSpace{Value: "s"}, "surface"})
}
