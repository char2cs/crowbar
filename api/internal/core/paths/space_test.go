package paths_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/paths"
)

func TestSpacePaths(t *testing.T) {
	const home = "/h"
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"extension", paths.SpaceExtensionDir(home, "s1", "git"), "/h/spaces/s1/git"},
		{"terminals", paths.SpaceTerminalsDir(home, "s1"), "/h/spaces/s1/terminals"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.got)
		})
	}
}
