package option_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

type toneCase struct {
	tone decorate.Tone
	want string
}

func (c toneCase) run(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	target := decorate.Target{Kind: decorate.TargetFolder, ID: "f"}
	badge := []decorate.Decoration{{Badge: &decorate.Badge{Tone: c.tone}}}
	requireEqual(t, decoration.NewDecorate(decorationfake.TableOf(source)).Set(target, "row.badges", badge), nil)
	requireEqual(t, source.Get(fake.Target{Kind: fake.TargetFolder, ID: "f"}, "row.badges")[0].Badge.Tone, c.want)
}

func TestDecorateMapsEveryToneAndFallsBackToNeutral(t *testing.T) {
	cases := []toneCase{
		{decorate.ToneNeutral, "neutral"},
		{decorate.ToneMuted, "muted"},
		{decorate.TonePositive, "positive"},
		{decorate.ToneNegative, "negative"},
		{decorate.ToneWarning, "warning"},
		{decorate.ToneAccent, "accent"},
		{"unknown", "neutral"},
	}
	for _, tc := range cases {
		t.Run(string(tc.tone), tc.run)
	}
}
