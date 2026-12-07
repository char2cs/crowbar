package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	gitdomain "github.com/char2cs/crowbar/api/internal/domain/git"
)

func handoffLockRecords(
	owners handoffOwners,
	workspaces []domain.Workspace,
) (
	records []handoffRecord,
) {
	for _, ws := range workspaces {
		key, ok := owners.key(ws.ID)
		lock := handoffLockOf(ws)
		if !ok || lock == (HandoffLock{}) {
			continue
		}
		records = append(records, handoffRecord{
			Key:    handoffLockPrefix + key,
			Value:  lock,
			Counts: handoffLockCounts(lock),
		})
	}
	return records
}

func handoffLockCounts(
	lock HandoffLock,
) (
	counts migrate.Counts,
) {
	counts = migrate.Counts{}
	if lock.LockOverride != nil {
		counts[handoffLocks] = 1
	}
	if lock.MergeStrategy != "" {
		counts[handoffStrategies] = 1
	}
	return counts
}

func handoffLockOf(
	ws domain.Workspace,
) (
	lock HandoffLock,
) {
	lock.LockOverride = ws.LockOverride
	if lock.LockOverride == nil && ws.Status == domain.WorkspaceStatusLocked {
		held := true
		lock.LockOverride = &held
	}
	if ws.MergeStrategy != "" && ws.MergeStrategy != gitdomain.MergeStrategyMerge {
		lock.MergeStrategy = string(ws.MergeStrategy)
	}
	return lock
}
