package record

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

const (
	EventKeyPrefix = "events:"
	EventPrefix    = "agentchat."
	AllEvents      = `^agentchat\.|^` + asynxModels.ForgetEventName + `$`
)

func RequireRecord(
	current *Record,
	operation string,
) error {
	if current == nil {
		return fmt.Errorf("%s: no thread: %w", operation, asynxModels.ErrValidation)
	}
	return nil
}
