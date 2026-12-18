package surface_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/surface"
)

func TestLiveSurfaces(t *testing.T) {
	tests := []struct {
		name string
		set  string
		want string
	}{
		{"empty defaults to chat", "", record.SurfaceChat},
		{"terminal", record.SurfaceTerminal, record.SurfaceTerminal},
		{"chat", record.SurfaceChat, record.SurfaceChat},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			surfaces := surface.NewSurfaces()
			assert.Equal(t, record.SurfaceChat, surfaces.Get("r1"))
			surfaces.Set("r1", tc.set)
			assert.Equal(t, tc.want, surfaces.Get("r1"))
			surfaces.Drop("r1")
			assert.Equal(t, record.SurfaceChat, surfaces.Get("r1"))
		})
	}
}
