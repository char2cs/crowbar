package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
)

type Actions interface {
	Get(folder string) []action.State
	Set(
		folder string,
		items []action.State,
	) error
}
