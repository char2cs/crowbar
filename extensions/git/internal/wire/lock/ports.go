package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	decorationlock "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/lockstore"
)

type Ports struct {
	Store       lockstore.Entries
	Badges      decorationlock.Badges
	Actions     decorationlock.Actions
	Constraints constraint.Rules
}
