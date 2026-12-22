package handoffscan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func LockRecords(
	owners handoffrecord.Owners,
	workspaces []legacy.Workspace,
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
	ws legacy.Workspace,
) (
	lock handoffrecord.Lock,
) {
	lock.LockOverride = ws.LockOverride
	if lock.LockOverride == nil && ws.Status == legacy.StatusLocked {
		held := true
		lock.LockOverride = &held
	}
	if ws.MergeStrategy != "" && ws.MergeStrategy != legacy.MergeStrategyMerge {
		lock.MergeStrategy = ws.MergeStrategy
	}
	return lock
}
