package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

const (
	eventKeyPrefix = "events:"
	eventPrefix    = "agentchat."
	allEvents      = `^agentchat\.|^` + asynxModels.ForgetEventName + `$`
)

func requireRecord(
	current *Record,
	operation string,
) error {
	if current == nil {
		return fmt.Errorf("%s: no thread: %w", operation, asynxModels.ErrValidation)
	}
	return nil
}
