package host

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestScreenShowsAndClearsChips(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	target := decorate.Target{Kind: "thread", ID: "t1"}
	chip := decorate.Chip{Icon: strPtr("i"), Segments: []decorate.Segment{{Text: "x"}}}
	screen := Screen{Host: host}
	if err := screen.Set(target, "s", []decorate.Decoration{{Chip: &chip}}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	shown := host.Decorations.Get(fake.Target{Kind: fake.TargetKind("thread"), ID: "t1"}, "s")
	if len(shown) != 1 || shown[0].Chip.Segments[0].Text != "x" {
		t.Fatalf("shown = %+v", shown)
	}
	if err := screen.Clear(target, "s"); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if got := host.Decorations.Get(fake.Target{Kind: fake.TargetKind("thread"), ID: "t1"}, "s"); len(got) != 0 {
		t.Fatalf("after Clear = %+v", got)
	}
}

func strPtr(value string) *string {
	return &value
}
