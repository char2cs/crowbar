package contract

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const loopReason = "loop"

type ContextChain struct {
	members []domain.ExtensionID
}

func (c ContextChain) Depth() (depth int) {
	return len(c.members)
}

func (c ContextChain) Descend(
	extension domain.ExtensionID,
) (
	next ContextChain,
	err error,
) {
	capped := len(c.members) >= model.InteropChainDepth
	repeated := slices.Contains(c.members, extension)
	if capped || repeated {
		return c, model.Denied{Denial: model.Refused{Reason: loopReason}}
	}
	return ContextChain{members: append(slices.Clone(c.members), extension)}, nil
}
