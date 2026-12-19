package host

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/fake"
)

func TestHostWatch_StopClearsCurrentAndStopsTheProc(t *testing.T) {
	proc := &fake.Proc{}
	hw := &hostWatch{proc: proc}
	hw.current.Store(true)

	hw.stop()

	assert.False(t, hw.current.Load())
	assert.Equal(t, 1, proc.Stops)
}
