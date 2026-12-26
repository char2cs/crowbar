package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type setCase struct {
	name    string
	inject  bool
	wantLen int
	wantErr bool
}

func (tc setCase) run(t *testing.T) {
	faults := fault.NewFaults()
	source := decoration.NewDecorations(faults)
	if tc.inject {
		faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFull, "quota"), 1)
	}
	client := surface.New(decoration.Table(source))
	badge := types.DecorationBadge(types.Badge{Tone: types.ToneNeutral})
	err := client.Set(types.TargetFolder("f1"), "badges", []types.Decoration{badge})
	expect.Equal(t, err != nil, tc.wantErr)
	expect.Equal(t, len(client.Get(types.TargetFolder("f1"), "badges")), tc.wantLen)
	expect.Equal(t, len(source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "badges")), tc.wantLen)
}

func TestTableRoundTripsDecorationsAndSurfacesFaults(t *testing.T) {
	cases := []setCase{
		{name: "set then get returns the badge", wantLen: 1},
		{name: "injected fault fails the set", inject: true, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestClearRemovesTheSurface(t *testing.T) {
	source := decoration.NewDecorations(fault.NewFaults())
	client := surface.New(decoration.Table(source))
	badge := types.DecorationBadge(types.Badge{Tone: types.ToneNeutral})
	expect.NoError(t, client.Set(types.TargetFolder("f1"), "badges", []types.Decoration{badge}))
	expect.NoError(t, client.Clear(types.TargetFolder("f1"), "badges"))
	expect.Equal(t, len(client.Get(types.TargetFolder("f1"), "badges")), 0)
}

func TestTableOfRoundTripsEachTargetKind(t *testing.T) {
	cases := []struct {
		name   string
		target types.Target
	}{
		{name: "folder", target: types.TargetFolder("a")},
		{name: "thread", target: types.TargetThread("a")},
		{name: "space", target: types.TargetSpace("a")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := decoration.NewDecorations(fault.NewFaults())
			client := surface.New(decoration.Table(source))
			badge := types.DecorationBadge(types.Badge{Tone: types.ToneNeutral})
			expect.NoError(t, client.Set(tc.target, "s", []types.Decoration{badge}))
			expect.Equal(t, len(client.Get(tc.target, "s")), 1)
			expect.NoError(t, client.Clear(tc.target, "s"))
			expect.Equal(t, len(client.Get(tc.target, "s")), 0)
		})
	}
}
