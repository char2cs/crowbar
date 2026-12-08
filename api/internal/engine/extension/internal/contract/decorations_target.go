package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	foreignSpace  = "file target is in space %s, not %s"
	unknownTarget = "target has an unknown shape"
)

func decorationTarget(
	target runtime.Target,
	spaceID string,
) (
	converted decoration.Target,
	err error,
) {
	switch value := target.(type) {
	case runtime.TargetFolder:
		return decoration.Target{Kind: decoration.TargetFolder, ID: value.Value}, nil
	case runtime.TargetThread:
		return decoration.Target{Kind: decoration.TargetThread, ID: value.Value}, nil
	case runtime.TargetSpace:
		return decoration.Target{Kind: decoration.TargetSpace, ID: value.Value}, nil
	case runtime.TargetPanel:
		return decoration.Target{Kind: decoration.TargetPanel, ID: value.Value}, nil
	case runtime.TargetFile:
		if value.Value.F0 != spaceID {
			return converted, model.Invalid{Reason: fmt.Sprintf(foreignSpace, value.Value.F0, spaceID)}
		}
		return decoration.Target{Kind: decoration.TargetFile, ID: value.Value.F1}, nil
	}
	return converted, model.Invalid{Reason: unknownTarget}
}
