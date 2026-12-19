package thread_test

import (
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	threadfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/thread"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type runningCase struct {
	name   string
	states []string
	want   bool
}

func (c runningCase) run(t *testing.T) {
	_, reader, _, host := threadfake.NewPort(t.TempDir())
	for index, state := range c.states {
		host.Threads.Seed(domainthread.ThreadInfo{ID: "t" + strconv.Itoa(index), SpaceID: "s1", State: state}, "wt:/a")
	}
	running, err := reader.Running("wt:/a")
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
	_, reader, _, host := threadfake.NewPort(t.TempDir())
	host.Faults.Inject(fault.CallThreadsList, fault.NewError(fault.KindUnavailable, "down"), 1)
	_, err := reader.Running("wt:/a")
	requireKind(t, err, problem.KindUnavailable)
}
