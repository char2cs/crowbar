package storage_test

import (
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestNewMigrateStoreWritesTheValue(t *testing.T) {
	backing := domainstorage.NewStorage(domainfault.NewFaults())
	requireNoError(t, storage.NewMigrateStore(storagefake.TableOf(backing)).Set("locks/a", []byte("one")))
	entry, found, err := backing.Get("locks/a")
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireEqual(t, string(entry.Value), "one")
}
