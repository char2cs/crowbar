package sequence

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/shadow"
)

func SerializedModeOrder() []int {
	return []int{
		shadow.DecModeCursorKeys,
		shadow.DecModeMouseNormal,
		shadow.DecModeMouseButton,
		shadow.DecModeMouseAny,
		shadow.DecModeMouseSGR,
		shadow.DecModeMouseURXVT,
		shadow.DecModeFocusEvents,
		shadow.DecModeBracketedPaste,
	}
}
