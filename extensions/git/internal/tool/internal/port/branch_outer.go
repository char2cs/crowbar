package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type BranchOuter interface {
	BranchOut(
		call guest.Call,
		args string,
	) (
		outcome guest.ToolOutcome,
		err error,
	)
}
