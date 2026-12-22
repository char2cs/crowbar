package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestPaths_KeepsTheOrderOfTheTrimmedBranches(t *testing.T) {
	paths := descriptor.Paths(" first ", "second")

	require.Len(t, paths, 2)
	assert.Equal(t, "first", paths[0].Source())
	assert.Equal(t, "second", paths[1].Source())
	assert.Equal(t, "first", paths.Literal())
}

func TestCloneSteps(t *testing.T) {
	source := []descriptor.InjectStep{{Verb: "pass_arg", Args: map[string]any{"arg": "a"}}}

	got := descriptor.CloneSteps(source)
	got[0].Args["arg"] = "mutated"

	assert.Equal(t, "a", source[0].Args["arg"])
	assert.Equal(t, "pass_arg", got[0].Verb)
	assert.Empty(t, descriptor.CloneSteps(nil))
}

func TestOfferName(t *testing.T) {
	testCases := []struct {
		name  string
		offer any
		want  string
	}{
		{"string", "allow", "allow"},
		{"single key mapping", map[string]any{"allow_always": nil}, "allow_always"},
		{"multi key mapping", map[string]any{"a": 1, "b": 2}, ""},
		{"empty mapping", map[string]any{}, ""},
		{"other type", 7, ""},
		{"nil", nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, descriptor.OfferName(testCase.offer))
		})
	}
}
