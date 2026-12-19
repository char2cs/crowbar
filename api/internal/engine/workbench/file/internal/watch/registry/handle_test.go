package registry

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/fake"
)

type stubTimer struct{ stopped bool }

func (t *stubTimer) Stop() bool {
	t.stopped = true
	return true
}

func TestHandle_Halt(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	proc := &fake.Proc{}
	h := &handle{cancel: cancel, proc: proc}

	h.halt()

	assert.Equal(t, 1, proc.Stops)
	assert.Error(t, ctx.Err())
}

func TestHandle_LingeringAt(t *testing.T) {
	tests := []struct {
		name  string
		setup func(h *handle) uint64
		want  bool
	}{
		{name: "no timer", setup: func(*handle) uint64 { return 0 }},
		{name: "current generation", setup: func(h *handle) uint64 {
			h.timer = &stubTimer{}
			return h.gen
		}, want: true},
		{name: "stopped timer invalidates the generation", setup: func(h *handle) uint64 {
			h.timer = &stubTimer{}
			gen := h.gen
			h.stopTimer()
			return gen
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &handle{}

			gen := tt.setup(h)

			assert.Equal(t, tt.want, h.lingeringAt(gen))
		})
	}
}

func TestHandle_StopTimerStopsTheTimer(t *testing.T) {
	timer := &stubTimer{}
	h := &handle{timer: timer}

	h.stopTimer()

	assert.True(t, timer.stopped)
	assert.Nil(t, h.timer)
}
