package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

type (
	State = action.State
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
