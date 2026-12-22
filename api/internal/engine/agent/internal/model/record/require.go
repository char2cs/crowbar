package record

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

func Require(
	current *Record,
	operation string,
) error {
	if current == nil {
		return fmt.Errorf("%s: no thread: %w", operation, asynxModels.ErrValidation)
	}
	return nil
}

func RequireNotFailed(
	record Record,
) error {
	if StateOf(record) == StateFailed {
		return ErrFailed
	}
	return nil
}
