package process_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
)

type errorCase struct {
	name    string
	failure fake.Error
	want    guest.Error
}

func (tc errorCase) run(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallProcessRun, tc.failure, 1)
	_, err := process.New(newTable(faults).imports()).Run(cli.Command{Template: "sh"})
	var got guest.Error
	if !errors.As(err, &got) || got != tc.want {
		t.Fatalf("got %v, want %+v", err, tc.want)
	}
}

func TestHostErrorsMapToGuestKinds(t *testing.T) {
	cases := []errorCase{
		{"refused", fake.NewError(fake.KindDeniedRefused, "no grant"), guest.Refused("no grant")},
		{"needs approval", fake.NewError(fake.KindDeniedNeedsApproval, "process:git"), guest.NeedsApproval("process:git")},
		{"unavailable", fake.NewError(fake.KindUnavailable, "gone"), guest.Error{Kind: guest.KindUnavailable, Message: "gone"}},
		{"invalid", fake.NewError(fake.KindInvalid, "bad"), guest.Invalid("bad")},
		{"not found", fake.NewError(fake.KindNotFound, "none"), guest.Error{Kind: guest.KindNotFound, Message: "none"}},
		{"conflict", fake.Conflict(7), guest.Error{Kind: guest.KindConflict, Message: "conflict", Revision: 7}},
		{"timeout", fake.NewError(fake.KindTimeout, "late"), guest.Error{Kind: guest.KindTimeout, Message: "timeout"}},
		{"cancelled", fake.NewError(fake.KindCancelled, "stop"), guest.Error{Kind: guest.KindCancelled, Message: "cancelled"}},
		{"failed", fake.NewError(fake.KindFailed, "boom"), guest.Failed("boom")},
		{"full", fake.NewError(fake.KindFull, "full"), guest.Error{Kind: guest.KindFull, Message: "full"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
