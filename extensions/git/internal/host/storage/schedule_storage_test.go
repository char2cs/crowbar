package storage_test

import (
	"testing"

	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestNewScheduleStorageListsSeededKeysByPrefix(t *testing.T) {
	backing, err := storagefake.Seeded("schedule/a", "other/b")
	requireNoError(t, err)
	keys, err := storage.NewScheduleStorage(storagefake.TableOf(backing)).List("schedule/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"schedule/a"})
}
