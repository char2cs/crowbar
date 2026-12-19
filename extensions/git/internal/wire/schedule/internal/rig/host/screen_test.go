package host

import (
	"testing"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domainview "github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainviewx "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

func TestScreenShowsAndClearsChips(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	target := domaintarget.Target{Kind: "thread", ID: "t1"}
	chip := domainview.Chip{Icon: strPtr("i"), Segments: []domainview.Segment{{Text: "x"}}}
	screen := Screen{Host: host}
	if err := screen.Set(target, "s", []domainview.Decoration{{Chip: &chip}}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	shown := host.Decorations.Get(domainviewx.Target{Kind: domainviewx.TargetKind("thread"), ID: "t1"}, "s")
	if len(shown) != 1 || shown[0].Chip.Segments[0].Text != "x" {
		t.Fatalf("shown = %+v", shown)
	}
	if err := screen.Clear(target, "s"); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if got := host.Decorations.Get(domainviewx.Target{Kind: domainviewx.TargetKind("thread"), ID: "t1"}, "s"); len(got) != 0 {
		t.Fatalf("after Clear = %+v", got)
	}
}

func strPtr(value string) *string {
	return &value
}
