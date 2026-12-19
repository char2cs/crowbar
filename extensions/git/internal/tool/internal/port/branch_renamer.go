package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type BranchRenamer interface {
	SetBranchName(
		call guest.Call,
		args string,
	) (
		outcome guest.ToolOutcome,
		err error,
	)
}
