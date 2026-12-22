package watch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHostWatch_StopClearsCurrentAndStopsTheProc(t *testing.T) {
	proc := &StubProc{}
	hw := &hostWatch{proc: proc}
	hw.current.Store(true)

	hw.stop()

	assert.False(t, hw.current.Load())
	assert.Equal(t, 1, proc.Stops)
}
