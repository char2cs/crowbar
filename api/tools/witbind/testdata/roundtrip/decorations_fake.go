//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type decorationsFake struct{ v *Verifier }

func AllTones() []bindings.Tone {
	return []bindings.Tone{
		bindings.ToneNeutral,
		bindings.ToneMuted,
		bindings.TonePositive,
		bindings.ToneNegative,
		bindings.ToneWarning,
		bindings.ToneAccent,
	}
}

func decorationList() []bindings.Decoration {
	return []bindings.Decoration{
		bindings.DecorationSubtitle{Value: bindings.Subtitle{
			Segments: []bindings.Segment{
				{Text: "a", Tone: bindings.TonePositive, Mono: true},
				{Text: "b", Tone: bindings.ToneMuted},
			},
			Priority: -5,
		}},
		bindings.DecorationBadge{Value: bindings.Badge{
			Icon:    ptr("i"),
			Tone:    bindings.ToneNegative,
			Tooltip: ptr("tip"),
			Lead:    true,
		}},
		bindings.DecorationChip{Value: bindings.Chip{
			Segments: []bindings.Segment{{Text: "c", Tone: bindings.ToneNeutral}},
			Action:   ptr("act"),
		}},
		bindings.DecorationNotice{Value: bindings.Notice{
			Text:   "n",
			Tone:   bindings.ToneWarning,
			TurnId: ptr("turn"),
			Params: []bindings.Tuple2[string, string]{pair("p", "q")},
		}},
		bindings.DecorationActions{Value: []bindings.ActionState{
			{Id: "one", Enabled: true, Checked: ptr(false), Label: ptr("label"), Params: []bindings.Tuple2[string, string]{}},
			{Id: "two", Params: []bindings.Tuple2[string, string]{}},
		}},
	}
}

func (f decorationsFake) Get(
	_ context.Context,
	target bindings.Target,
	surface string,
) (
	[]bindings.Decoration,
	error,
) {
	f.v.matches("decorations.get", []any{target, surface}, []any{bindings.TargetPanel{Value: "p"}, "surface"})
	return decorationList(), nil
}

func (f decorationsFake) Set(
	_ context.Context,
	target bindings.Target,
	surface string,
	items []bindings.Decoration,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	got := []any{target, surface, items}
	want := []any{bindings.TargetFile{Value: pair("a", "b")}, "surface", decorationList()}
	return replyUnit(f.v, "decorations.set", got, want)
}

func (f decorationsFake) Clear(
	_ context.Context,
	target bindings.Target,
	surface string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "decorations.clear", []any{target, surface}, []any{bindings.TargetSpace{Value: "s"}, "surface"})
}
