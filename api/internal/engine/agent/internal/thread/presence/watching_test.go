package presence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/assert"
)

func TestLiveRunningBeginEnd(t *testing.T) {
	running := presence.NewRunning()
	assert.False(t, running.Is("t1"))
	assert.False(t, running.End("t1"))

	assert.True(t, running.Begin("t1"))
	assert.False(t, running.Begin("t1"))
	assert.True(t, running.Is("t1"))
	assert.False(t, running.Is("t2"))

	assert.True(t, running.End("t1"))
	assert.False(t, running.Is("t1"))
}
