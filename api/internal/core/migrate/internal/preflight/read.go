package preflight

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
)

type Read struct {
	Layout  int
	View    outcome.View
	Refusal *Refusal
}
