package option_test

import (
	"testing"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domainview "github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainviewx "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
)

type toneCase struct {
	tone domainview.Tone
	want string
}

func (c toneCase) run(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	target := domaintarget.Target{Kind: domaintarget.Folder, ID: "f"}
	badge := []domainview.Decoration{{Badge: &domainview.Badge{Tone: c.tone}}}
	rootfix.RequireEqual(t, decoration.NewDecorate(rootfix.TableOf(source)).Set(target, "row.badges", badge), nil)
	rootfix.RequireEqual(t, source.Get(domainviewx.Target{Kind: domainviewx.TargetFolder, ID: "f"}, "row.badges")[0].Badge.Tone, c.want)
}

func TestDecorateMapsEveryToneAndFallsBackToNeutral(t *testing.T) {
	cases := []toneCase{
		{domainview.ToneNeutral, "neutral"},
		{domainview.ToneMuted, "muted"},
		{domainview.TonePositive, "positive"},
		{domainview.ToneNegative, "negative"},
		{domainview.ToneWarning, "warning"},
		{domainview.ToneAccent, "accent"},
		{"unknown", "neutral"},
	}
	for _, tc := range cases {
		t.Run(string(tc.tone), tc.run)
	}
}
