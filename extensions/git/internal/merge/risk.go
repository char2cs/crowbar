package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
)

type (
	Risk = audit.Risk
)

const (
	RemovalForced  = audit.RemovalForced
	RemovalPlain   = audit.RemovalPlain
	StrategyMerge  = plan.StrategyMerge
	StrategyRebase = plan.StrategyRebase
	StrategySquash = plan.StrategySquash
)
