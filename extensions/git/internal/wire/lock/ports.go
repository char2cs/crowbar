package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

type Ports struct {
	Store       storage.LockStore
	Badges      decoration.Badges
	Actions     decoration.Actions
	Constraints constraint.Rules
}
