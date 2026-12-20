package host

import (
	"testing"

	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domainview "github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestScheduleScreenReadsAndClearsTheChipsOnATarget(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	icon := "i"
	if err := (Screen{Host: host}).Set(domaintarget.Target{Kind: "thread", ID: "t1"}, "s", []domainview.Decoration{{Chip: &domainview.Chip{Icon: &icon}}}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	target := row.Target{Kind: "thread", ID: "t1"}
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
