package storage_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func decodedKind(
	t *testing.T,
	fault fake.Error,
) (
	kind guest.ErrorKind,
	revision uint64,
) {
	t.Helper()
	faults := fake.NewFaults()
	faults.Inject(fake.CallStorageGet, fault, 1)
	reader := storage.NewReviewReader(tableOf(fake.NewStorage(faults)))
	_, _, err := reader.Get("review/a/1")
	var failure guest.Error
	if !errors.As(err, &failure) {
		t.Fatalf("Get error = %#v, want a guest error", err)
	}
	return failure.Kind, failure.Revision
}

func TestDecodeErrorMapsEveryKindToTheGuestContract(t *testing.T) {
	cases := []struct {
		name         string
		fault        fake.Error
		want         guest.ErrorKind
		wantRevision uint64
	}{
		{"refused", fake.NewError(fake.KindDeniedRefused, "loop"), guest.KindRefused, 0},
		{"needs approval", fake.NewError(fake.KindDeniedNeedsApproval, "process:git"), guest.KindNeedsApproval, 0},
		{"unavailable", fake.NewError(fake.KindUnavailable, "down"), guest.KindUnavailable, 0},
		{"invalid", fake.NewError(fake.KindInvalid, "bad"), guest.KindInvalid, 0},
		{"not found", fake.NewError(fake.KindNotFound, "gone"), guest.KindNotFound, 0},
		{"conflict", fake.Conflict(7), guest.KindConflict, 7},
		{"timeout", fake.NewError(fake.KindTimeout, ""), guest.KindTimeout, 0},
		{"cancelled", fake.NewError(fake.KindCancelled, ""), guest.KindCancelled, 0},
		{"failed", fake.NewError(fake.KindFailed, "boom"), guest.KindFailed, 0},
		{"full", fake.NewError(fake.KindFull, ""), guest.KindFull, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kind, revision := decodedKind(t, tc.fault)
			requireEqual(t, kind, tc.want)
			requireEqual(t, revision, tc.wantRevision)
		})
	}
}
