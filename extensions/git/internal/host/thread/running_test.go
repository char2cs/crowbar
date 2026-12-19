package thread_test

import (
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type runningCase struct {
	name   string
	states []string
	want   bool
}

func (c runningCase) run(t *testing.T) {
	port, host := newPort(t)
	for index, state := range c.states {
		host.Threads.Seed(thread.ThreadInfo{ID: "t" + strconv.Itoa(index), SpaceID: "s1", State: state}, "wt:/a")
	}
	running, err := port.Running("wt:/a")
	requireNoError(t, err)
	if running != c.want {
		t.Fatalf("running = %v, want %v", running, c.want)
	}
}

func TestRunning(t *testing.T) {
	cases := []runningCase{
		{name: "empty folder"},
		{name: "idle threads", states: []string{"ready", "pending", "failed"}},
		{name: "one working thread", states: []string{"ready", "running"}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRunningReturnsListFailures(t *testing.T) {
	port, host := newPort(t)
	host.Faults.Inject(fault.CallThreadsList, fault.NewError(fault.KindUnavailable, "down"), 1)
	_, err := port.Running("wt:/a")
	requireKind(t, err, guest.KindUnavailable)
}
