package sequence

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
)

func SerializedModeOrder() []int {
	return []int{
		decmode.DecModeCursorKeys,
		decmode.DecModeMouseNormal,
		decmode.DecModeMouseButton,
		decmode.DecModeMouseAny,
		decmode.DecModeMouseSGR,
		decmode.DecModeMouseURXVT,
		decmode.DecModeFocusEvents,
		decmode.DecModeBracketedPaste,
	}
}
