package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	foreignSpace  = "file target is in space %s, not %s"
	unknownTarget = "target has an unknown shape"
)

func decorationTarget(
	target wittypes.Target,
	spaceID string,
) (
	converted decoration.Target,
	err error,
) {
	switch value := target.(type) {
	case wittypes.TargetFolder:
		return decoration.Target{Kind: decoration.TargetFolder, ID: value.Value}, nil
	case wittypes.TargetThread:
		return decoration.Target{Kind: decoration.TargetThread, ID: value.Value}, nil
	case wittypes.TargetSpace:
		return decoration.Target{Kind: decoration.TargetSpace, ID: value.Value}, nil
	case wittypes.TargetPanel:
		return decoration.Target{Kind: decoration.TargetPanel, ID: value.Value}, nil
	case wittypes.TargetFile:
		if value.Value.F0 != spaceID {
			return converted, fault.Invalid{Reason: fmt.Sprintf(foreignSpace, value.Value.F0, spaceID)}
		}
		return decoration.Target{Kind: decoration.TargetFile, ID: value.Value.F1}, nil
	}
	return converted, fault.Invalid{Reason: unknownTarget}
}
