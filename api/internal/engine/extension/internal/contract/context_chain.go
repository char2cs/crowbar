package contract

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

const loopReason = "loop"

type ContextChain struct {
	members []extension.ID
}

func (c ContextChain) Depth() (depth int) {
	return len(c.members)
}

func (c ContextChain) Descend(
	extension extension.ID,
) (
	next ContextChain,
	err error,
) {
	capped := len(c.members) >= ceiling.InteropChainDepth
	repeated := slices.Contains(c.members, extension)
	if capped || repeated {
		return c, verdict.Denied{Denial: verdict.Refused{Reason: loopReason}}
	}
	return ContextChain{members: append(slices.Clone(c.members), extension)}, nil
}
