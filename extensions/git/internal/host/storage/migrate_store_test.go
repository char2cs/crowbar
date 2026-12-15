package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestMigrateStoreOverwritesWithoutARevision(t *testing.T) {
	store := fake.NewStorage(fake.NewFaults())
	migrated := storage.NewMigrateStore(tableOf(store))
	requireNoError(t, migrated.Set("locks/a", []byte("one")))
	requireNoError(t, migrated.Set("locks/a", []byte("two")))
	entry, found, err := store.Get("locks/a")
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireEqual(t, string(entry.Value), "two")
	requireEqual(t, entry.Revision, uint64(2))
}

func TestMigrateStorePropagatesFaults(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallStorageSet, fake.NewError(fake.KindFull, "quota"), 1)
	migrated := storage.NewMigrateStore(tableOf(fake.NewStorage(faults)))
	requireError(t, migrated.Set("locks/a", nil))
}
