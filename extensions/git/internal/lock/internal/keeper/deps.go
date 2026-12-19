package keeper

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/rule"
)

type Deps struct {
	Store       record.Store
	Badges      badge.Badges
	Actions     action.Actions
	Constraints rule.Constraints
}
