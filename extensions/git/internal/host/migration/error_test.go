package migration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
)

func TestHandoffReportsTheHostFailureWithItsKind(t *testing.T) {
	cases := []failureCase{
		{"refused", fake.NewError(fake.KindDeniedRefused, "no"), guest.Refused("no")},
		{"needs approval", fake.NewError(fake.KindDeniedNeedsApproval, "fs"), guest.NeedsApproval("fs")},
		{"unavailable", fake.NewError(fake.KindUnavailable, "down"), guest.Error{Kind: guest.KindUnavailable, Message: "down"}},
		{"invalid", fake.NewError(fake.KindInvalid, "bad"), guest.Invalid("bad")},
		{"not found", fake.NewError(fake.KindNotFound, "gone"), guest.Error{Kind: guest.KindNotFound, Message: "gone"}},
		{"conflict", fake.Conflict(7), guest.Error{Kind: guest.KindConflict, Message: "revision 7", Revision: 7}},
		{"timeout", fake.NewError(fake.KindTimeout, ""), guest.Error{Kind: guest.KindTimeout, Message: "timeout"}},
		{"cancelled", fake.NewError(fake.KindCancelled, ""), guest.Error{Kind: guest.KindCancelled, Message: "cancelled"}},
		{"full", fake.NewError(fake.KindFull, ""), guest.Error{Kind: guest.KindFull, Message: "full"}},
		{"failed", fake.NewError(fake.KindFailed, "boom"), guest.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type failureCase struct {
	name    string
	failure fake.Error
	want    guest.Error
}

func (tc failureCase) check(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallMigrationHandoff, tc.failure, 1)
	_, err := migration.New(table(fake.NewMigration(faults))).Handoff()
	var got guest.Error
	if !errors.As(err, &got) || got != tc.want {
		t.Fatalf("Handoff() error = %+v, want %+v", got, tc.want)
	}
}
