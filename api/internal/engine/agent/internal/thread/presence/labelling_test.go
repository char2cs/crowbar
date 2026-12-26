package presence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/assert"
)

func TestLiveSurfaces(t *testing.T) {
	tests := []struct {
		name string
		set  string
		want string
	}{
		{"empty defaults to chat", "", model.SurfaceChat},
		{"terminal", model.SurfaceTerminal, model.SurfaceTerminal},
		{"chat", model.SurfaceChat, model.SurfaceChat},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			surfaces := presence.NewSurfaces()
			assert.Equal(t, model.SurfaceChat, surfaces.Get("r1"))
			surfaces.Set("r1", tc.set)
			assert.Equal(t, tc.want, surfaces.Get("r1"))
			surfaces.Drop("r1")
			assert.Equal(t, model.SurfaceChat, surfaces.Get("r1"))
		})
	}
}
