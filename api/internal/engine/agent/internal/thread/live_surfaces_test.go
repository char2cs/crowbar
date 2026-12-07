package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestLiveSurfaces(t *testing.T) {
	tests := []struct {
		name string
		set  string
		want string
	}{
		{"empty defaults to chat", "", thread.SurfaceChat},
		{"terminal", thread.SurfaceTerminal, thread.SurfaceTerminal},
		{"chat", thread.SurfaceChat, thread.SurfaceChat},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			surfaces := thread.NewLiveSurfaces()
			assert.Equal(t, thread.SurfaceChat, surfaces.Get("r1"))
			surfaces.Set("r1", tc.set)
			assert.Equal(t, tc.want, surfaces.Get("r1"))
			surfaces.Drop("r1")
			assert.Equal(t, thread.SurfaceChat, surfaces.Get("r1"))
		})
	}
}
