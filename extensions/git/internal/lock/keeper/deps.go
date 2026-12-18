package keeper

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
)

type Deps struct {
	Store       record.Store
	Badges      badge.Badges
	Actions     action.Actions
	Constraints rule.Constraints
}
