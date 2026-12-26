package migrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
)

const viewedSegment = "/viewed"

func (s *service) carryViewed(
	owner string,
	entry record.Entry,
) error {
	var marks map[string]string
	if err := codec.DecodeJSON(entry.Value, &marks); err != nil {
		return record.Error{Key: entry.Key, Reason: err.Error()}
	}
	if len(marks) == 0 {
		return nil
	}
	data, err := codec.EncodeJSON(marks)
	if err != nil {
		return fmt.Errorf("migrate: encode viewed marks %s: %w", owner, err)
	}
	if err = s.deps.Store.Set(reviewPrefix+owner+viewedSegment, data); err != nil {
		return fmt.Errorf("migrate: set viewed marks %s: %w", owner, err)
	}
	return nil
}
