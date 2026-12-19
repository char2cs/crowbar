package storage_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/fixture/kvfix"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func conflictOf(err error) (
	revision uint64,
	conflicted bool,
) {
	var conflict review.ConflictError
	return conflict.Revision, errors.As(err, &conflict)
}

func setAt(
	writer storage.ReviewWriter,
	revision uint64,
) error {
	return writer.Set("review/a/1", []byte("new"), revision)
}

func deleteAt(
	writer storage.ReviewWriter,
	revision uint64,
) error {
	return writer.Delete("review/a/1", revision)
}

func TestReviewWriterGuardsWritesByRevision(t *testing.T) {
	cases := []struct {
		name  string
		stale uint64
		write func(
			writer storage.ReviewWriter,
			revision uint64,
		) error
	}{
		{"set at current", 0, setAt},
		{"set stale", 1, setAt},
		{"delete at current", 0, deleteAt},
		{"delete stale", 1, deleteAt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := domainstorage.NewStorage(fault.NewFaults())
			current, err := store.Set("review/a/1", []byte("old"), nil)
			kvfix.RequireNoError(t, err)
			err = tc.write(storage.NewReviewWriter(kvfix.TableOf(store)), current+tc.stale)
			_, conflicted := conflictOf(err)
			kvfix.RequireEqual(t, conflicted, tc.stale != 0)
			kvfix.RequireEqual(t, err == nil, tc.stale == 0)
		})
	}
}

func TestReviewWriterReportsTheRevisionItLostTo(t *testing.T) {
	store := domainstorage.NewStorage(fault.NewFaults())
	current, err := store.Set("review/a/1", []byte("old"), nil)
	kvfix.RequireNoError(t, err)
	err = storage.NewReviewWriter(kvfix.TableOf(store)).Set("review/a/1", nil, current+1)
	revision, _ := conflictOf(err)
	kvfix.RequireEqual(t, revision, current)
}

func TestReviewWriterLeavesOtherFailuresUntouched(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallStorageSet, fault.NewError(fault.KindFull, "quota"), 1)
	err := storage.NewReviewWriter(kvfix.TableOf(domainstorage.NewStorage(faults))).Set("review/a/1", nil, 0)
	kvfix.RequireKind(t, err, problem.KindFull)
	_, conflicted := conflictOf(err)
	kvfix.RequireEqual(t, conflicted, false)
}
