package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestKnownSurfaceKind(t *testing.T) {
	testCases := []struct {
		name string
		want bool
	}{
		{spec.SurfaceChat, true},
		{spec.SurfaceTerminal, true},
		{"", false},
		{"voice", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, spec.KnownSurfaceKind(testCase.name))
		})
	}
}
