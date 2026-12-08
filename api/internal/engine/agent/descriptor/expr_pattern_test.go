package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestPattern_KeepsTheTrimmedSourceAndTheCompiledExpression(t *testing.T) {
	branch, err := descriptor.Pattern(" name ", `^mcp__(?P<v>.+)$`)

	require.NoError(t, err)
	assert.Equal(t, "name", branch.Source())
	assert.NotNil(t, branch.Regexp())
}

func TestPattern_Rejects(t *testing.T) {
	testCases := []struct {
		name    string
		pattern string
	}{
		{"without group v", `^mcp__(.+)$`},
		{"bad syntax", `^mcp__(?P<v>.+`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := descriptor.Pattern("name", testCase.pattern)

			assert.Error(t, err)
		})
	}
}
