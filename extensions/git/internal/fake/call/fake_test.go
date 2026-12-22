package call_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
)

func newCalls() (
	*call.Fake,
	*clock.Clock,
) {
	timeSource := clock.New(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	return call.NewCalls(fault.NewFaults(), timeSource), timeSource
}

func TestCallsListByTopic(t *testing.T) {
	calls, _ := newCalls()
	timeout := turn.ToolResult{Text: "timed out"}
	first := calls.Pending(60000, timeout, "wt:/a")
	calls.Pending(60000, timeout, "wt:/b")
	third := calls.Pending(60000, timeout, "wt:/a")
	expect.Equal(t, calls.List("wt:/a"), []string{first, third})
}

func TestCallsListOrdersNumericallyPastNine(t *testing.T) {
	calls, _ := newCalls()
	var want []string
	for range 11 {
		want = append(want, calls.Pending(1000, turn.ToolResult{}, "wt"))
	}
	expect.Equal(t, calls.List("wt"), want)
}

type settleCase struct {
	name string
	act  func(
		calls *call.Fake,
		waitID string,
	) error
	want call.Completion
}

func (c settleCase) run(t *testing.T) {
	calls, _ := newCalls()
	waitID := calls.Pending(1000, turn.ToolResult{}, "wt")
	expect.NoError(t, c.act(calls, waitID))
	expect.Equal(t, calls.Completions(), []call.Completion{c.want})
	expect.Equal(t, len(calls.List("wt")), 0)
	expect.Kind(t, c.act(calls, waitID), fault.KindNotFound)
}

func TestCallsCompleteAndFail(t *testing.T) {
	cases := []settleCase{
		{
			name: "complete answers the parked call",
			act: func(
				calls *call.Fake,
				waitID string,
			) error {
				return calls.Complete(waitID, turn.ToolResult{Text: "new comment"})
			},
			want: call.Completion{WaitID: "wait-1", Result: turn.ToolResult{Text: "new comment"}},
		},
		{
			name: "fail answers with a reason",
			act: func(
				calls *call.Fake,
				waitID string,
			) error {
				return calls.Fail(waitID, "git is off")
			},
			want: call.Completion{WaitID: "wait-1", Failure: "git is off"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type expireCase struct {
	name      string
	advance   time.Duration
	wantTimed bool
}

func (c expireCase) run(t *testing.T) {
	calls, timeSource := newCalls()
	onTimeout := turn.ToolResult{Text: "no new comments"}
	waitID := calls.Pending(60000, onTimeout, "wt")
	timeSource.Advance(c.advance)
	calls.Expire()
	want := []call.Completion(nil)
	if c.wantTimed {
		want = []call.Completion{{WaitID: waitID, Result: onTimeout, TimedOut: true}}
	}
	expect.Equal(t, calls.Completions(), want)
}

func TestCallsExpire(t *testing.T) {
	cases := []expireCase{
		{name: "before the deadline nothing expires", advance: 59 * time.Second},
		{name: "at the deadline the on-timeout result is delivered", advance: 60 * time.Second, wantTimed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCallsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	calls := call.NewCalls(faults, clock.New(time.Time{}))
	waitID := calls.Pending(1, turn.ToolResult{}, "wt")
	faults.Inject(fault.CallCallsComplete, fault.NewError(fault.KindUnavailable, "down"), 1)
	faults.Inject(fault.CallCallsFail, fault.NewError(fault.KindUnavailable, "down"), 1)
	expect.Kind(t, calls.Complete(waitID, turn.ToolResult{}), fault.KindUnavailable)
	expect.Kind(t, calls.Fail(waitID, "x"), fault.KindUnavailable)
	expect.Equal(t, len(calls.List("wt")), 1)
}
