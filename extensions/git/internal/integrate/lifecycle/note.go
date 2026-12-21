package lifecycle

import (
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

const conflictsPending = "conflicts pending"

func NoteFor(outcome plan.Outcome) string {
	if outcome.ConflictsPending {
		return conflictsPending
	}
	return ""
}
