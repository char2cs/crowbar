package sequence

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/shadow"
)

func TestSerializedModeOrder(t *testing.T) {
	want := []int{
		shadow.DecModeCursorKeys,
		shadow.DecModeMouseNormal,
		shadow.DecModeMouseButton,
		shadow.DecModeMouseAny,
		shadow.DecModeMouseSGR,
		shadow.DecModeMouseURXVT,
		shadow.DecModeFocusEvents,
		shadow.DecModeBracketedPaste,
	}
	assert.Equal(t, want, SerializedModeOrder())
}
