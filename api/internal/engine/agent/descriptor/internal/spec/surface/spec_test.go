package surface_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
)

func TestKnownKind(t *testing.T) {
	testCases := []struct {
		name string
		want bool
	}{
		{surface.Chat, true},
		{surface.Terminal, true},
		{"", false},
		{"voice", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, surface.KnownKind(testCase.name))
		})
	}
}
