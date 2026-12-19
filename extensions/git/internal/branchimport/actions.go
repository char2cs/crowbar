package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Actions interface {
	Get(folder string) []lock.State
	Set(
		folder string,
		items []lock.State,
	) error
}
