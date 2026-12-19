package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type Merge interface {
	WorkAtRisk(req merge.RiskRequest) (
		risk merge.Risk,
		err error,
	)
}
