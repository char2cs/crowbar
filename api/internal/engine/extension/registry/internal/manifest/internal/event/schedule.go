package event

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	whileSpaceOpen  = "space-open"
	reasonEvery     = "must be a duration of at least %s"
	reasonEveryForm = "must be a duration such as 5m"
)

func CheckSchedule(parsed document.Manifest) error {
	ids := make([]string, 0, len(parsed.Schedule))
	for index, entry := range parsed.Schedule {
		if err := validateEntry(refuse.Element(refuse.KeySchedule, index), entry); err != nil {
			return err
		}
		ids = append(ids, entry.ID)
	}
	return refuse.Duplicate(refuse.KeySchedule, ids)
}

func validateEntry(
	key string,
	entry document.ScheduleEntry,
) error {
	if !charset.IsToken(entry.ID) {
		return refuse.Reject(refuse.Member(key, "id"), refuse.ReasonToken)
	}
	if err := refuse.OneOf(refuse.Member(key, "while"), entry.While, whileSpaceOpen); err != nil {
		return err
	}
	every, err := time.ParseDuration(entry.Every)
	if err != nil {
		return refuse.Reject(refuse.Member(key, "every"), reasonEveryForm)
	}
	if every < ceiling.MinScheduleInterval {
		return refuse.Rejectf(refuse.Member(key, "every"), reasonEvery, ceiling.MinScheduleInterval)
	}
	return nil
}
