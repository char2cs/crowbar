package risk

import (
	audit "github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
)

type Merge interface {
	WorkAtRisk(req audit.RiskRequest) (
		risk audit.Risk,
		err error,
	)
}
