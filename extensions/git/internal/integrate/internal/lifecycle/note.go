package lifecycle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

const conflictsPending = "conflicts pending"

func NoteFor(outcome merge.Outcome) string {
	if outcome.ConflictsPending {
		return conflictsPending
	}
	return ""
}
