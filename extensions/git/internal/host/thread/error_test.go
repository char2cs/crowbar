package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type failureCase struct {
	name  string
	fault fake.Error
	want  guest.Error
}

func (c failureCase) run(t *testing.T) {
	port, host := newPort(t)
	host.Faults.Inject(fake.CallThreadsList, c.fault, 1)
	_, err := port.List("wt:/a")
	if got := failureOf(t, err); got != c.want {
		t.Fatalf("failure = %+v, want %+v", got, c.want)
	}
}

func TestFailuresDecodeToGuestErrors(t *testing.T) {
	cases := []failureCase{
		{name: "refused", fault: fake.NewError(fake.KindDeniedRefused, "loop cap"), want: guest.Error{Kind: guest.KindRefused, Message: "loop cap"}},
		{name: "needs approval", fault: fake.NewError(fake.KindDeniedNeedsApproval, "process:git"), want: guest.Error{Kind: guest.KindNeedsApproval, Message: "process:git"}},
		{name: "unavailable", fault: fake.NewError(fake.KindUnavailable, "down"), want: guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{name: "invalid", fault: fake.NewError(fake.KindInvalid, "bad"), want: guest.Error{Kind: guest.KindInvalid, Message: "bad"}},
		{name: "not found", fault: fake.NewError(fake.KindNotFound, "gone"), want: guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{name: "conflict", fault: fake.Conflict(4), want: guest.Error{Kind: guest.KindConflict, Revision: 4}},
		{name: "timeout", fault: fake.NewError(fake.KindTimeout, ""), want: guest.Error{Kind: guest.KindTimeout}},
		{name: "cancelled", fault: fake.NewError(fake.KindCancelled, ""), want: guest.Error{Kind: guest.KindCancelled}},
		{name: "full", fault: fake.NewError(fake.KindFull, ""), want: guest.Error{Kind: guest.KindFull}},
		{name: "failed", fault: fake.NewError(fake.KindFailed, "exit 1"), want: guest.Error{Kind: guest.KindFailed, Message: "exit 1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestUnitFailuresDecodeToGuestErrors(t *testing.T) {
	port, host := newPort(t)
	host.Faults.Inject(fake.CallThreadsDelete, fake.NewError(fake.KindFull, ""), 1)
	requireKind(t, port.Delete("t1"), guest.KindFull)
}
