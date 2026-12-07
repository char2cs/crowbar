package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestArgString(t *testing.T) {
	testCases := []struct {
		name  string
		input any
		want  string
	}{
		{"string", "a", "a"},
		{"nil", nil, ""},
		{"int", 7, "7"},
		{"bool", true, "true"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, spec.ArgString(testCase.input))
		})
	}
}
