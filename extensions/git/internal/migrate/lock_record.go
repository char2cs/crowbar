package migrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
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

func (s *service) carryLock(
	owner string,
	entry record.Entry,
) error {
	var recordValue lockRecord
	if err := codec.DecodeJSON(entry.Value, &recordValue); err != nil {
		return record.Error{Key: entry.Key, Reason: err.Error()}
	}
	recordValue = recordValue.nonDefault()
	if recordValue.empty() {
		return nil
	}
	data, err := codec.EncodeJSON(recordValue)
	if err != nil {
		return fmt.Errorf("migrate: encode lock %s: %w", owner, err)
	}
	if err = s.deps.Store.Set(lockPrefix+owner, data); err != nil {
		return fmt.Errorf("migrate: set lock %s: %w", owner, err)
	}
	return nil
}
