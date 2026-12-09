package migrate

import (
	"encoding/json"
	"fmt"
)

const viewedSegment = "/viewed"

func (s *Service) carryViewed(
	owner string,
	entry Entry,
) error {
	var marks map[string]string
	if err := json.Unmarshal(entry.Value, &marks); err != nil {
		return RecordError{Key: entry.Key, Reason: err.Error()}
	}
	if len(marks) == 0 {
		return nil
	}
	data, err := json.Marshal(marks)
	if err != nil {
		return fmt.Errorf("migrate: encode viewed marks %s: %w", owner, err)
	}
	if err = s.deps.Store.Set(reviewPrefix+owner+viewedSegment, data); err != nil {
		return fmt.Errorf("migrate: set viewed marks %s: %w", owner, err)
	}
	return nil
}
