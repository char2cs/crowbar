package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type failureCase struct {
	name     string
	fault    fake.Error
	kind     guest.ErrorKind
	message  string
	revision uint64
}

func TestFailuresDecodeToGuestErrors(t *testing.T) {
	cases := []failureCase{
		{name: "refused", fault: fake.NewError(fake.KindDeniedRefused, "loop cap"), kind: guest.KindRefused, message: "loop cap"},
		{name: "needs approval", fault: fake.NewError(fake.KindDeniedNeedsApproval, "process:git"), kind: guest.KindNeedsApproval, message: "process:git"},
		{name: "unavailable", fault: fake.NewError(fake.KindUnavailable, "down"), kind: guest.KindUnavailable, message: "down"},
		{name: "invalid", fault: fake.NewError(fake.KindInvalid, "bad"), kind: guest.KindInvalid, message: "bad"},
		{name: "not found", fault: fake.NewError(fake.KindNotFound, "gone"), kind: guest.KindNotFound, message: "gone"},
		{name: "conflict", fault: fake.Conflict(4), kind: guest.KindConflict, message: "", revision: 4},
		{name: "timeout", fault: fake.NewError(fake.KindTimeout, ""), kind: guest.KindTimeout},
		{name: "cancelled", fault: fake.NewError(fake.KindCancelled, ""), kind: guest.KindCancelled},
		{name: "full", fault: fake.NewError(fake.KindFull, ""), kind: guest.KindFull},
		{name: "failed", fault: fake.NewError(fake.KindFailed, "exit 1"), kind: guest.KindFailed, message: "exit 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (c failureCase) run(t *testing.T) {
	port, host := newPort(t)
	host.Faults.Inject(fake.CallFoldersList, c.fault, 1)
	_, err := port.List("s1")
	failure := failureOf(t, err)
	got := guest.Error{Kind: failure.Kind, Message: failure.Message, Revision: failure.Revision}
	want := guest.Error{Kind: c.kind, Message: c.message, Revision: c.revision}
	if got != want {
		t.Fatalf("failure = %+v, want %+v", got, want)
	}
}

func TestUnitFailuresDecodeToGuestErrors(t *testing.T) {
	port, host := newPort(t)
	host.Faults.Inject(fake.CallFoldersRemove, fake.NewError(fake.KindFull, ""), 1)
	requireKind(t, port.Remove("s1", "repo:/a"), guest.KindFull)
}
