package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestPattern_CompilesOnceAndKeepsTheCaptureGroup(t *testing.T) {
	branch, err := spec.Pattern(" name ", `^mcp__.+?__(?P<v>.+)$`)

	require.NoError(t, err)
	assert.Equal(t, "name", branch.Source())
	require.NotNil(t, branch.Regexp())
	assert.Equal(t, branch.Regexp().SubexpIndex("v"), branch.CaptureGroup())
}

func TestPattern_Rejects(t *testing.T) {
	testCases := []struct {
		name    string
		pattern string
	}{
		{"syntax", `^mcp__(?P<v>.+`},
		{"no group v", `^mcp__(.+)$`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := spec.Pattern("name", testCase.pattern)

			assert.Error(t, err)
		})
	}
}
