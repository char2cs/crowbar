package host

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestScheduleScreenReadsAndClearsTheChipsOnATarget(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	icon := "i"
	if err := (Screen{Host: host}).Set(decorate.Target{Kind: "thread", ID: "t1"}, "s", []decorate.Decoration{{Chip: &decorate.Chip{Icon: &icon}}}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	target := schedule.Target{Kind: "thread", ID: "t1"}
	view := ScheduleScreen{Host: host}
	items := view.Get(target, "s")
	if len(items) != 1 || *items[0].Chip.Icon != "i" {
		t.Fatalf("Get = %+v", items)
	}
	if err := view.Clear(target, "s"); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if got := view.Get(target, "s"); len(got) != 0 {
		t.Fatalf("after Clear = %+v", got)
	}
}
