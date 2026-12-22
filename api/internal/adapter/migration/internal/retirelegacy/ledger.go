package retirelegacy

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Ledger struct {
	Step    step.ID
	Layout  int
	Settled func(
		marks tally.Marks,
		notes map[string]tally.Note,
	) bool
}
