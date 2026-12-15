package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestMarkedRecordsAndClearsBadgedPaths(t *testing.T) {
	marked := storage.NewMarked(tableOf(fake.NewStorage(fake.NewFaults())))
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
	_, err = storage.NewMarked(tableOf(store)).Badged("folder-1")
	requireError(t, err)
}

func TestMarkedPropagatesFaults(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallStorageSet, fake.NewError(fake.KindFull, "quota"), 1)
	faults.Inject(fake.CallStorageGet, fake.NewError(fake.KindUnavailable, "down"), 1)
	faults.Inject(fake.CallStorageDelete, fake.NewError(fake.KindUnavailable, "down"), 1)
	marked := storage.NewMarked(tableOf(fake.NewStorage(faults)))
	requireError(t, marked.Record("folder-2", []string{"/a"}))
	_, err := marked.Badged("folder-2")
	requireError(t, err)
	requireError(t, marked.Record("folder-2", nil))
}
