package lifecycle

import (
	"fmt"

	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

const conflictsPending = "conflicts pending"

func NoteFor(outcome plan.Outcome) string {
	if outcome.ConflictsPending {
		return conflictsPending
	}
	return ""
}

func Failed(
	step string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("integrate: %s: %w", step, err)
}
