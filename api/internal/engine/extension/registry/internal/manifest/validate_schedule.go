package manifest

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	whileSpaceOpen  = "space-open"
	reasonEvery     = "must be a duration of at least %s"
	reasonEveryForm = "must be a duration such as 5m"
)

func validateSchedule(parsed Manifest) error {
	ids := make([]string, 0, len(parsed.Schedule))
	for index, entry := range parsed.Schedule {
		if err := validateEntry(element(keySchedule, index), entry); err != nil {
			return err
		}
		ids = append(ids, entry.ID)
	}
	return rejectDuplicate(keySchedule, ids)
}

func validateEntry(
	key string,
	entry ScheduleEntry,
) error {
	if !isToken(entry.ID) {
		return reject(member(key, "id"), reasonToken)
	}
	if err := requireOneOf(member(key, "while"), entry.While, whileSpaceOpen); err != nil {
		return err
	}
	every, err := time.ParseDuration(entry.Every)
	if err != nil {
		return reject(member(key, "every"), reasonEveryForm)
	}
	if every < ceiling.MinScheduleInterval {
		return rejectf(member(key, "every"), reasonEvery, ceiling.MinScheduleInterval)
	}
	return nil
}
