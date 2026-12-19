package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

type (
	State                  = action.State
	Badge                  = badge.Badge
	Deps                   = keeper.Deps
	Rule                   = rule.Rule
	Effect                 = scope.Effect
	Entry                  = scope.Entry
	Kind                   = scope.Kind
	Operation              = scope.Operation
	RuleOn                 = scope.RuleOn
	Strategy               = scope.Strategy
	Folder                 = site.Folder
	ConflictError          = veto.ConflictError
	ConstraintRefusedError = veto.ConstraintRefusedError
	InvalidStrategyError   = veto.InvalidStrategyError
	RefusedError           = veto.RefusedError
)

const (
	ActionLock      = keeper.ActionLock
	ActionUnlock    = keeper.ActionUnlock
	EffectDeny      = scope.EffectDeny
	EffectRun       = scope.EffectRun
	KindPlaceholder = scope.KindPlaceholder
	KindWorktree    = scope.KindWorktree
	OnFileWrite     = scope.OnFileWrite
	OnMove          = scope.OnMove
	Rename          = scope.Rename
	StrategyMerge   = scope.StrategyMerge
	StrategyRebase  = scope.StrategyRebase
	StrategySquash  = scope.StrategySquash
)
