package decorationhost

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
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
	converted subject.Target,
	err error,
) {
	switch value := target.(type) {
	case runtime.TargetFolder:
		return subject.Target{Kind: subject.TargetFolder, ID: value.Value}, nil
	case runtime.TargetThread:
		return subject.Target{Kind: subject.TargetThread, ID: value.Value}, nil
	case runtime.TargetSpace:
		return subject.Target{Kind: subject.TargetSpace, ID: value.Value}, nil
	case runtime.TargetPanel:
		return subject.Target{Kind: subject.TargetPanel, ID: value.Value}, nil
	case runtime.TargetFile:
		if value.Value.F0 != spaceID {
			return converted, fault.Invalid{Reason: fmt.Sprintf(foreignSpace, value.Value.F0, spaceID)}
		}
		return subject.Target{Kind: subject.TargetFile, ID: value.Value.F1}, nil
	}
	return converted, fault.Invalid{Reason: unknownTarget}
}
