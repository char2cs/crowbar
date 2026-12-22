package markstore_test

import (
	"errors"
	"reflect"
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/markstore"
)

func TestMarkedRecordsAndClearsBadgedPaths(t *testing.T) {
	marked := markstore.New(storagefake.TableOf(domainstorage.NewStorage(domainfault.NewFaults())))
	cases := []struct {
		name   string
		record []string
		want   []string
	}{
		{"nothing recorded yet", nil, nil},
		{"two paths", []string{"/a", "/b"}, []string{"/a", "/b"}},
		{"replaced", []string{"/c"}, []string{"/c"}},
		{"cleared", nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireNoError(t, marked.Record("folder-1", tc.record))
			got, err := marked.Badged("folder-1")
			requireNoError(t, err)
			requireEqual(t, got, tc.want)
		})
	}
}

func TestMarkedReportsCorruptRecords(t *testing.T) {
	backing := domainstorage.NewStorage(domainfault.NewFaults())
	_, err := backing.Set("badged/folder-1", []byte("{"), nil)
	requireNoError(t, err)
	_, err = markstore.New(storagefake.TableOf(backing)).Badged("folder-1")
	requireError(t, err)
}

func TestMarkedPropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call domainfault.CallName
		kind domainfault.ErrorKind
		want problem.ErrorKind
		run  func(markstore.Paths) error
	}{
		{"record full", domainfault.CallStorageSet, domainfault.KindFull, problem.KindFull, func(m markstore.Paths) error {
			return m.Record("folder-2", []string{"/a"})
		}},
		{"badged unavailable", domainfault.CallStorageGet, domainfault.KindUnavailable, problem.KindUnavailable, func(m markstore.Paths) error {
			_, err := m.Badged("folder-2")
			return err
		}},
		{"clear unavailable", domainfault.CallStorageDelete, domainfault.KindUnavailable, problem.KindUnavailable, func(m markstore.Paths) error {
			return m.Record("folder-2", nil)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := domainfault.NewFaults()
			faults.Inject(tc.call, domainfault.NewError(tc.kind, "fault"), 1)
			marked := markstore.New(storagefake.TableOf(domainstorage.NewStorage(faults)))
			requireKind(t, tc.run(marked), tc.want)
		})
	}
}

func TestNewMarkedRecordsAndListsBadgedPaths(t *testing.T) {
	marked := markstore.New(storagefake.TableOf(domainstorage.NewStorage(domainfault.NewFaults())))
	requireNoError(t, marked.Record("f1", []string{"a.go"}))
	paths, err := marked.Badged("f1")
	requireNoError(t, err)
	requireEqual(t, paths, []string{"a.go"})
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
