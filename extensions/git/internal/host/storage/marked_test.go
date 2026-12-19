package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestMarkedRecordsAndClearsBadgedPaths(t *testing.T) {
	marked := storage.NewMarked(storagefake.TableOf(fake.NewStorage(fake.NewFaults())))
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
	store := fake.NewStorage(fake.NewFaults())
	_, err := store.Set("badged/folder-1", []byte("{"), nil)
	requireNoError(t, err)
	_, err = storage.NewMarked(storagefake.TableOf(store)).Badged("folder-1")
	requireError(t, err)
}

func TestMarkedPropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call fake.CallName
		kind fake.ErrorKind
		want problem.ErrorKind
		run  func(storage.Marked) error
	}{
		{"record full", fake.CallStorageSet, fake.KindFull, problem.KindFull, func(m storage.Marked) error {
			return m.Record("folder-2", []string{"/a"})
		}},
		{"badged unavailable", fake.CallStorageGet, fake.KindUnavailable, problem.KindUnavailable, func(m storage.Marked) error {
			_, err := m.Badged("folder-2")
			return err
		}},
		{"clear unavailable", fake.CallStorageDelete, fake.KindUnavailable, problem.KindUnavailable, func(m storage.Marked) error {
			return m.Record("folder-2", nil)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fake.NewFaults()
			faults.Inject(tc.call, fake.NewError(tc.kind, "fault"), 1)
			marked := storage.NewMarked(storagefake.TableOf(fake.NewStorage(faults)))
			requireKind(t, tc.run(marked), tc.want)
		})
	}
}
