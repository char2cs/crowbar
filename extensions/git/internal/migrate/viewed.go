package migrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const viewedSegment = "/viewed"

func (s *Service) carryViewed(
	owner string,
	entry Entry,
) error {
	var marks map[string]string
	if err := guest.DecodeJSON(entry.Value, &marks); err != nil {
		return RecordError{Key: entry.Key, Reason: err.Error()}
	}
	if len(marks) == 0 {
		return nil
	}
	data, err := guest.EncodeJSON(marks)
	if err != nil {
		return fmt.Errorf("migrate: encode viewed marks %s: %w", owner, err)
	}
	if err = s.deps.Store.Set(reviewPrefix+owner+viewedSegment, data); err != nil {
		return fmt.Errorf("migrate: set viewed marks %s: %w", owner, err)
	}
	return nil
}
