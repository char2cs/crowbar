package contract

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	foreignSpace  = "file target is in space %s, not %s"
	unknownTarget = "target has an unknown shape"
)

func decorationTarget(
	target wit.Target,
	spaceID string,
) (
	converted decoration.Target,
	err error,
) {
	switch value := target.(type) {
	case wit.TargetFolder:
		return decoration.Target{Kind: decoration.TargetFolder, ID: value.Value}, nil
	case wit.TargetThread:
		return decoration.Target{Kind: decoration.TargetThread, ID: value.Value}, nil
	case wit.TargetSpace:
		return decoration.Target{Kind: decoration.TargetSpace, ID: value.Value}, nil
	case wit.TargetPanel:
		return decoration.Target{Kind: decoration.TargetPanel, ID: value.Value}, nil
	case wit.TargetFile:
		if value.Value.F0 != spaceID {
			return converted, model.Invalid{Reason: fmt.Sprintf(foreignSpace, value.Value.F0, spaceID)}
		}
		return decoration.Target{Kind: decoration.TargetFile, ID: value.Value.F1}, nil
	}
	return converted, model.Invalid{Reason: unknownTarget}
}
