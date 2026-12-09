package fake_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func newCalls() (
	*fake.Calls,
	*fake.Clock,
) {
	clock := fake.NewClock(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	return fake.NewCalls(fake.NewFaults(), clock), clock
}

func TestCallsListByTopic(t *testing.T) {
	calls, _ := newCalls()
	timeout := fake.ToolResult{Text: "timed out"}
	first := calls.Pending(60000, timeout, "wt:/a")
	calls.Pending(60000, timeout, "wt:/b")
	third := calls.Pending(60000, timeout, "wt:/a")
	requireEqual(t, calls.List("wt:/a"), []string{first, third})
}

func TestCallsListOrdersNumericallyPastNine(t *testing.T) {
	calls, _ := newCalls()
	var want []string
	for range 11 {
		want = append(want, calls.Pending(1000, fake.ToolResult{}, "wt"))
	}
	requireEqual(t, calls.List("wt"), want)
}

type settleCase struct {
	name string
	act  func(
		calls *fake.Calls,
		waitID string,
	) error
	want fake.Completion
}

func (c settleCase) run(t *testing.T) {
	calls, _ := newCalls()
	waitID := calls.Pending(1000, fake.ToolResult{}, "wt")
	requireNoError(t, c.act(calls, waitID))
	requireEqual(t, calls.Completions(), []fake.Completion{c.want})
	requireEqual(t, len(calls.List("wt")), 0)
	requireKind(t, c.act(calls, waitID), fake.KindNotFound)
}

func TestCallsCompleteAndFail(t *testing.T) {
	cases := []settleCase{
		{
			name: "complete answers the parked call",
			act: func(
				calls *fake.Calls,
				waitID string,
			) error {
				return calls.Complete(waitID, fake.ToolResult{Text: "new comment"})
			},
			want: fake.Completion{WaitID: "wait-1", Result: fake.ToolResult{Text: "new comment"}},
		},
		{
			name: "fail answers with a reason",
			act: func(
				calls *fake.Calls,
				waitID string,
			) error {
				return calls.Fail(waitID, "git is off")
			},
			want: fake.Completion{WaitID: "wait-1", Failure: "git is off"},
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
	calls, clock := newCalls()
	onTimeout := fake.ToolResult{Text: "no new comments"}
	waitID := calls.Pending(60000, onTimeout, "wt")
	clock.Advance(c.advance)
	calls.Expire()
	want := []fake.Completion(nil)
	if c.wantTimed {
		want = []fake.Completion{{WaitID: waitID, Result: onTimeout, TimedOut: true}}
	}
	requireEqual(t, calls.Completions(), want)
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
	faults := fake.NewFaults()
	calls := fake.NewCalls(faults, fake.NewClock(time.Time{}))
	waitID := calls.Pending(1, fake.ToolResult{}, "wt")
	faults.Inject(fake.CallCallsComplete, fake.NewError(fake.KindUnavailable, "down"), 1)
	faults.Inject(fake.CallCallsFail, fake.NewError(fake.KindUnavailable, "down"), 1)
	requireKind(t, calls.Complete(waitID, fake.ToolResult{}), fake.KindUnavailable)
	requireKind(t, calls.Fail(waitID, "x"), fake.KindUnavailable)
	requireEqual(t, len(calls.List("wt")), 1)
}
