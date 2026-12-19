package storage_test

import (
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/fixture/kvfix"
)

func TestMarkedRecordsAndClearsBadgedPaths(t *testing.T) {
	marked := storage.NewMarked(kvfix.TableOf(domainstorage.NewStorage(domainfault.NewFaults())))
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
			kvfix.RequireNoError(t, marked.Record("folder-1", tc.record))
			got, err := marked.Badged("folder-1")
			kvfix.RequireNoError(t, err)
			kvfix.RequireEqual(t, got, tc.want)
		})
	}
}

func TestMarkedReportsCorruptRecords(t *testing.T) {
	store := domainstorage.NewStorage(domainfault.NewFaults())
	_, err := store.Set("badged/folder-1", []byte("{"), nil)
	kvfix.RequireNoError(t, err)
	_, err = storage.NewMarked(kvfix.TableOf(store)).Badged("folder-1")
	kvfix.RequireError(t, err)
}

func TestMarkedPropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call domainfault.CallName
		kind domainfault.ErrorKind
		want problem.ErrorKind
		run  func(storage.Marked) error
	}{
		{"record full", domainfault.CallStorageSet, domainfault.KindFull, problem.KindFull, func(m storage.Marked) error {
			return m.Record("folder-2", []string{"/a"})
		}},
		{"badged unavailable", domainfault.CallStorageGet, domainfault.KindUnavailable, problem.KindUnavailable, func(m storage.Marked) error {
			_, err := m.Badged("folder-2")
			return err
		}},
		{"clear unavailable", domainfault.CallStorageDelete, domainfault.KindUnavailable, problem.KindUnavailable, func(m storage.Marked) error {
			return m.Record("folder-2", nil)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := domainfault.NewFaults()
			faults.Inject(tc.call, domainfault.NewError(tc.kind, "fault"), 1)
			marked := storage.NewMarked(kvfix.TableOf(domainstorage.NewStorage(faults)))
			kvfix.RequireKind(t, tc.run(marked), tc.want)
		})
	}
}
