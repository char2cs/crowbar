package migrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const defaultStrategy = "merge"

type lockRecord struct {
	LockOverride  *bool  `json:"lockOverride,omitempty"`
	MergeStrategy string `json:"mergeStrategy,omitempty"`
}

func (r lockRecord) nonDefault() lockRecord {
	if r.MergeStrategy == defaultStrategy {
		r.MergeStrategy = ""
	}
	return r
}

func (r lockRecord) empty() bool {
	return r.LockOverride == nil && r.MergeStrategy == ""
}

func (s *Service) carryLock(
	owner string,
	entry Entry,
) error {
	var record lockRecord
	if err := guest.DecodeJSON(entry.Value, &record); err != nil {
		return RecordError{Key: entry.Key, Reason: err.Error()}
	}
	record = record.nonDefault()
	if record.empty() {
		return nil
	}
	data, err := guest.EncodeJSON(record)
	if err != nil {
		return fmt.Errorf("migrate: encode lock %s: %w", owner, err)
	}
	if err = s.deps.Store.Set(lockPrefix+owner, data); err != nil {
		return fmt.Errorf("migrate: set lock %s: %w", owner, err)
	}
	return nil
}
