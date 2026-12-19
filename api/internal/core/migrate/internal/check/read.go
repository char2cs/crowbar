package check

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
)

type Read struct {
	Layout  int
	View    view.View
	Refusal *Refusal
}
