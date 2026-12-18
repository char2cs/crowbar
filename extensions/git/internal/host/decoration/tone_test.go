package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

type toneCase struct {
	tone view.Tone
	want string
}

func (c toneCase) run(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	target := target.Target{Kind: target.TargetFolder, ID: "f"}
	badge := []view.Decoration{{Badge: &view.Badge{Tone: c.tone}}}
	requireEqual(t, decoration.NewDecorate(tableOf(source)).Set(target, "row.badges", badge), nil)
	requireEqual(t, source.Get(fake.Target{Kind: fake.TargetFolder, ID: "f"}, "row.badges")[0].Badge.Tone, c.want)
}

func TestDecorateMapsEveryToneAndFallsBackToNeutral(t *testing.T) {
	cases := []toneCase{
		{view.ToneNeutral, "neutral"},
		{view.ToneMuted, "muted"},
		{view.TonePositive, "positive"},
		{view.ToneNegative, "negative"},
		{view.ToneWarning, "warning"},
		{view.ToneAccent, "accent"},
		{"unknown", "neutral"},
	}
	for _, tc := range cases {
		t.Run(string(tc.tone), tc.run)
	}
}
