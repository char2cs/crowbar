package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/fixture/kvfix"
)

func TestReviewReaderGetReturnsValueAndRevision(t *testing.T) {
	store := fake.NewStorage(fake.NewFaults())
	_, err := store.Set("review/a/1", []byte("one"), nil)
	kvfix.RequireNoError(t, err)
	revision, err := store.Set("review/a/1", []byte("two"), nil)
	kvfix.RequireNoError(t, err)
	reader := storage.NewReviewReader(kvfix.TableOf(store))
	cases := []struct {
		name      string
		key       string
		wantFound bool
		wantValue string
		wantRev   uint64
	}{
		{"present", "review/a/1", true, "two", revision},
		{"absent", "review/a/9", false, "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, found, err := reader.Get(tc.key)
			kvfix.RequireNoError(t, err)
			kvfix.RequireEqual(t, found, tc.wantFound)
			kvfix.RequireEqual(t, string(entry.Value), tc.wantValue)
			kvfix.RequireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func TestReviewReaderPropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call fake.CallName
		run  func(storage.ReviewReader) error
	}{
		{"get", fake.CallStorageGet, func(r storage.ReviewReader) error {
			_, _, err := r.Get("review/a/1")
			return err
		}},
		{"list", fake.CallStorageList, func(r storage.ReviewReader) error {
			_, err := r.List("review/")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fake.NewFaults()
			faults.Inject(tc.call, fake.NewError(fake.KindUnavailable, "down"), 1)
			reader := storage.NewReviewReader(kvfix.TableOf(fake.NewStorage(faults)))
			kvfix.RequireKind(t, tc.run(reader), problem.KindUnavailable)
		})
	}
}
