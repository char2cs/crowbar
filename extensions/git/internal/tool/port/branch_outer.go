package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type BranchOuter interface {
	BranchOut(
		call invocation.Call,
		args string,
	) (
		outcome answer.ToolOutcome,
		err error,
	)
}
