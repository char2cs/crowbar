package reviewstore_test

import (
	"errors"
	"reflect"
	"testing"

	reviewstore "github.com/char2cs/crowbar/extensions/git/internal/host/storage/reviewstore"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestReviewReaderGetReturnsValueAndRevision(t *testing.T) {
	store := domainstorage.NewStorage(fault.NewFaults())
	_, err := store.Set("review/a/1", []byte("one"), nil)
	requireNoError(t, err)
	revision, err := store.Set("review/a/1", []byte("two"), nil)
	requireNoError(t, err)
	reader := storage.NewReviewReader(storagefake.TableOf(store))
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
			requireNoError(t, err)
			requireEqual(t, found, tc.wantFound)
			requireEqual(t, string(entry.Value), tc.wantValue)
			requireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func TestReviewReaderPropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call fault.CallName
		run  func(reviewstore.ReviewReader) error
	}{
		{"get", fault.CallStorageGet, func(r reviewstore.ReviewReader) error {
			_, _, err := r.Get("review/a/1")
			return err
		}},
		{"list", fault.CallStorageList, func(r reviewstore.ReviewReader) error {
			_, err := r.List("review/")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fault.NewFaults()
			faults.Inject(tc.call, fault.NewError(fault.KindUnavailable, "down"), 1)
			reader := storage.NewReviewReader(storagefake.TableOf(domainstorage.NewStorage(faults)))
			requireKind(t, tc.run(reader), problem.KindUnavailable)
		})
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	var failure problem.Error
	if !errors.As(err, &failure) {
		t.Fatalf("got %v, want a guest error of kind %q", err, want)
	}
	requireEqual(t, failure.Kind, want)
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
