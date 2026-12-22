package lockstore_test

import (
	"errors"
	"reflect"
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/lockstore"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestLockEntriesGet(t *testing.T) {
	cases := []struct {
		name      string
		key       string
		wantFound bool
		wantValue string
		wantRev   uint64
	}{
		{"present", "locks/a", true, "one", 1},
		{"missing", "locks/missing", false, "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locks := lockstore.New(storagefake.TableOf(domainstorage.NewStorage(domainfault.NewFaults())))
			requireNoError(t, locks.Set("locks/a", []byte("one"), 0))
			entry, found, err := locks.Get(tc.key)
			requireNoError(t, err)
			requireEqual(t, found, tc.wantFound)
			requireEqual(t, string(entry.Value), tc.wantValue)
			requireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func lockConflictOf(err error) (
	revision uint64,
	conflicted bool,
) {
	var conflict veto.ConflictError
	conflicted = errors.As(err, &conflict)
	return conflict.Revision, conflicted
}

func TestLockEntriesSetGuardsByRevision(t *testing.T) {
	cases := []struct {
		name         string
		seed         []string
		Revision     uint64
		wantConflict bool
		wantRevision uint64
	}{
		{"create at revision zero", nil, 0, false, 0},
		{"stale revision zero on existing key", []string{"locks/a"}, 0, true, 1},
		{"matching revision", []string{"locks/a"}, 1, false, 0},
		{"stale revision", []string{"locks/a", "locks/a"}, 1, true, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locks := lockstore.New(storagefake.TableOf(seeded(t, tc.seed...)))
			err := locks.Set("locks/a", []byte("two"), tc.Revision)
			revision, conflicted := lockConflictOf(err)
			requireEqual(t, conflicted, tc.wantConflict)
			requireEqual(t, revision, tc.wantRevision)
			requireEqual(t, err == nil, !tc.wantConflict)
		})
	}
}

func TestLockEntriesPropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call domainfault.CallName
		kind domainfault.ErrorKind
		want problem.ErrorKind
		run  func(lockstore.Entries) error
	}{
		{"get unavailable", domainfault.CallStorageGet, domainfault.KindUnavailable, problem.KindUnavailable, func(l lockstore.Entries) error {
			_, _, err := l.Get("locks/a")
			return err
		}},
		{"set full", domainfault.CallStorageSet, domainfault.KindFull, problem.KindFull, func(l lockstore.Entries) error {
			return l.Set("locks/a", nil, 0)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := domainfault.NewFaults()
			faults.Inject(tc.call, domainfault.NewError(tc.kind, "fault"), 1)
			locks := lockstore.New(storagefake.TableOf(domainstorage.NewStorage(faults)))
			requireKind(t, tc.run(locks), tc.want)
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

func requireError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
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

func seeded(
	t *testing.T,
	keys ...string,
) *domainstorage.Storage {
	t.Helper()
	backing, err := storagefake.Seeded(keys...)
	requireNoError(t, err)
	return backing
}

func TestNewLockEntriesRoundTripsAnEntry(t *testing.T) {
	locks := lockstore.New(storagefake.TableOf(domainstorage.NewStorage(domainfault.NewFaults())))
	requireNoError(t, locks.Set("locks/a", []byte("one"), 0))
	entry, found, err := locks.Get("locks/a")
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireEqual(t, string(entry.Value), "one")
}
