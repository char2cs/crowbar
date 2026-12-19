package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/save"
)

type (
	Risk            = audit.Risk
	RiskRequest     = audit.RiskRequest
	Files           = dep.Files
	Git             = dep.Git
	Logger          = dep.Logger
	ReparentRequest = move.ReparentRequest
	Outcome         = plan.Outcome
	Request         = plan.Request
	Strategy        = plan.Strategy
	CommitRequest   = save.CommitRequest
)

const (
	RemovalForced  = audit.RemovalForced
	RemovalPlain   = audit.RemovalPlain
	StrategyMerge  = plan.StrategyMerge
	StrategyRebase = plan.StrategyRebase
	StrategySquash = plan.StrategySquash
)
