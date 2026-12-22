package handoffscan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func LockRecords(
	owners handoffrecord.Owners,
	workspaces []workspace.Workspace,
) (
	records []handoffrecord.Record,
) {
	for _, ws := range workspaces {
		key, ok := owners.Key(ws.ID)
		lock := handoffLockOf(ws)
		if !ok || lock == (handoffrecord.Lock{}) {
			continue
		}
		records = append(records, handoffrecord.Record{
			Key:    handoffrecord.LockPrefix + key,
			Value:  lock,
			Counts: handoffLockCounts(lock),
		})
	}
	return records
}

func handoffLockCounts(
	lock handoffrecord.Lock,
) (
	counts tally.Counts,
) {
	counts = tally.Counts{}
	if lock.LockOverride != nil {
		counts[handoffrecord.Locks] = 1
	}
	if lock.MergeStrategy != "" {
		counts[handoffrecord.Strategies] = 1
	}
	return counts
}

func handoffLockOf(
	ws workspace.Workspace,
) (
	lock handoffrecord.Lock,
) {
	lock.LockOverride = ws.LockOverride
	if lock.LockOverride == nil && ws.Status == workspace.StatusLocked {
		held := true
		lock.LockOverride = &held
	}
	if ws.MergeStrategy != "" && ws.MergeStrategy != workspace.MergeStrategyMerge {
		lock.MergeStrategy = ws.MergeStrategy
	}
	return lock
}
