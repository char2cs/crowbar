package scope

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

const LoopReason = "loop"

type Chain struct {
	members []domain.ExtensionID
}

func (c Chain) Depth() (depth int) {
	return len(c.members)
}

func (c Chain) Descend(
	extension domain.ExtensionID,
) (
	next Chain,
	err error,
) {
	capped := len(c.members) >= ceiling.InteropChainDepth
	repeated := slices.Contains(c.members, extension)
	if capped || repeated {
		return c, verdict.Denied{Denial: verdict.Refused{Reason: LoopReason}}
	}
	return Chain{members: append(slices.Clone(c.members), extension)}, nil
}
