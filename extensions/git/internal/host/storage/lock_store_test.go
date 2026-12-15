package storage_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestLockStoreWritesWithRevisionGuards(t *testing.T) {
	locks := storage.NewLockStore(tableOf(fake.NewStorage(fake.NewFaults())))
	requireNoError(t, locks.Set("locks/a", []byte("one"), 0))
	entry, found, err := locks.Get("locks/a")
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireEqual(t, string(entry.Value), "one")
	requireEqual(t, entry.Revision, uint64(1))
	_, found, err = locks.Get("locks/missing")
	requireNoError(t, err)
	requireEqual(t, found, false)
	var conflict lock.ConflictError
	err = locks.Set("locks/a", []byte("two"), 0)
	requireEqual(t, errors.As(err, &conflict), true)
	requireEqual(t, conflict.Revision, uint64(1))
}

func TestLockStorePropagatesFaults(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallStorageGet, fake.NewError(fake.KindUnavailable, "down"), 1)
	faults.Inject(fake.CallStorageSet, fake.NewError(fake.KindFull, "quota"), 1)
	locks := storage.NewLockStore(tableOf(fake.NewStorage(faults)))
	_, _, err := locks.Get("locks/a")
	requireError(t, err)
	requireError(t, locks.Set("locks/a", nil, 0))
}
