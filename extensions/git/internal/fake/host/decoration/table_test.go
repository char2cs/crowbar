package decorationfake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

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
			client := surface.Client{Imports: decorationfake.TableOf(source)}
			badge := types.DecorationBadge(types.Badge{Tone: types.ToneNeutral})
			expect.NoError(t, client.Set(tc.target, "s", []types.Decoration{badge}))
			expect.Equal(t, len(client.Get(tc.target, "s")), 1)
			expect.NoError(t, client.Clear(tc.target, "s"))
			expect.Equal(t, len(client.Get(tc.target, "s")), 0)
		})
	}
}
