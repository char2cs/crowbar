package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestScheduleStorageListsAndDeletesWithoutARevision(t *testing.T) {
	cases := []struct {
		name   string
		Delete string
		prefix string
		want   []string
	}{
		{"delete one then list prefix", "schedule/a", "schedule/", []string{"schedule/b"}},
		{"delete other prefix then list", "other/c", "schedule/", []string{"schedule/a", "schedule/b"}},
		{"list other prefix", "schedule/a", "other/", []string{"other/c"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			schedule := storage.NewScheduleStorage(storagefake.TableOf(seeded(t, "schedule/a", "schedule/b", "other/c")))
			requireNoError(t, schedule.Delete(tc.Delete))
			keys, err := schedule.List(tc.prefix)
			requireNoError(t, err)
			requireEqual(t, keys, tc.want)
		})
	}
}

func TestScheduleStoragePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call fault.CallName
		run  func(storage.ScheduleStorage) error
	}{
		{"delete", fault.CallStorageDelete, func(s storage.ScheduleStorage) error {
			return s.Delete("schedule/a")
		}},
		{"list", fault.CallStorageList, func(s storage.ScheduleStorage) error {
			_, err := s.List("schedule/")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fault.NewFaults()
			faults.Inject(tc.call, fault.NewError(fault.KindUnavailable, "down"), 1)
			schedule := storage.NewScheduleStorage(storagefake.TableOf(domainstorage.NewStorage(faults)))
			requireKind(t, tc.run(schedule), problem.KindUnavailable)
		})
	}
}

func TestNewScheduleStorageListsSeededKeysByPrefix(t *testing.T) {
	backing, err := storagefake.Seeded("schedule/a", "other/b")
	requireNoError(t, err)
	keys, err := storage.NewScheduleStorage(storagefake.TableOf(backing)).List("schedule/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"schedule/a"})
}

func seeded(
	t *testing.T,
	keys ...string,
) *domainstorage.Storage {
	t.Helper()
	backing, err := storagefake.Seeded(keys...)
	requireNoError(t, err)
	return backing
}
