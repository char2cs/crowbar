package store_test

import (
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

func writeAll(
	t *testing.T,
	migrated storage.MigrateStore,
	values []string,
) {
	t.Helper()
	for _, value := range values {
		requireNoError(t, migrated.Set("locks/a", []byte(value)))
	}
}

func TestMigrateStoreOverwritesWithoutARevision(t *testing.T) {
	cases := []struct {
		name      string
		writes    []string
		wantValue string
		wantRev   uint64
	}{
		{"first write", []string{"one"}, "one", 1},
		{"overwrite", []string{"one", "two"}, "two", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			backing := domainstorage.NewStorage(domainfault.NewFaults())
			migrated := store.Migrate{Store: kv.Client{Imports: storagefake.TableOf(backing)}}
			writeAll(t, migrated, tc.writes)
			entry, found, err := backing.Get("locks/a")
			requireNoError(t, err)
			requireEqual(t, found, true)
			requireEqual(t, string(entry.Value), tc.wantValue)
			requireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func TestMigrateStorePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		kind domainfault.ErrorKind
		want problem.ErrorKind
	}{
		{"full", domainfault.KindFull, problem.KindFull},
		{"unavailable", domainfault.KindUnavailable, problem.KindUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := domainfault.NewFaults()
			faults.Inject(domainfault.CallStorageSet, domainfault.NewError(tc.kind, "fault"), 1)
			migrated := store.Migrate{Store: kv.Client{Imports: storagefake.TableOf(domainstorage.NewStorage(faults))}}
			requireKind(t, migrated.Set("locks/a", nil), tc.want)
		})
	}
}
