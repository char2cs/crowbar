package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/fixture/kvfix"
)

func TestReviewReaderGetReturnsValueAndRevision(t *testing.T) {
	store := domainstorage.NewStorage(fault.NewFaults())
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
		call fault.CallName
		run  func(storage.ReviewReader) error
	}{
		{"get", fault.CallStorageGet, func(r storage.ReviewReader) error {
			_, _, err := r.Get("review/a/1")
			return err
		}},
		{"list", fault.CallStorageList, func(r storage.ReviewReader) error {
			_, err := r.List("review/")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fault.NewFaults()
			faults.Inject(tc.call, fault.NewError(fault.KindUnavailable, "down"), 1)
			reader := storage.NewReviewReader(kvfix.TableOf(domainstorage.NewStorage(faults)))
			kvfix.RequireKind(t, tc.run(reader), problem.KindUnavailable)
		})
	}
}
