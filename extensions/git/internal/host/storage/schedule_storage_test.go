package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestScheduleStorageListsAndDeletesWithoutARevision(t *testing.T) {
	schedule := storage.NewScheduleStorage(tableOf(seeded(t, "schedule/a", "schedule/b", "other/c")))
	requireNoError(t, schedule.Delete("schedule/a"))
	keys, err := schedule.List("schedule/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"schedule/b"})
}

func TestScheduleStoragePropagatesFaults(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallStorageDelete, fake.NewError(fake.KindUnavailable, "down"), 1)
	schedule := storage.NewScheduleStorage(tableOf(fake.NewStorage(faults)))
	requireError(t, schedule.Delete("schedule/a"))
}
