package halt

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func Message(
	reason Reason,
	s step.Step,
	cause error,
) string {
	return fmt.Sprintf("migration step %d %q %s: %v", s.Number, s.Name, verb(reason), cause)
}

func verb(
	reason Reason,
) string {
	switch reason {
	case PlanFailed:
		return "could not be planned"
	case Preflight, NoImpl:
		return "cannot run"
	case VerifyFailed:
		return "failed verification"
	case LayoutNewer, LayoutUnreadable, LedgerCorrupt, IOFailed, StepFailed:
	}
	return "failed"
}
