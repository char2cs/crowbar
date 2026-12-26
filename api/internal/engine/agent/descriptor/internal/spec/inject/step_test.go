package inject_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
)

func TestInjectStep_DecodesTheSingleKeyForm(t *testing.T) {
	var steps []inject.Step

	require.NoError(t, yaml.Unmarshal([]byte(`
- pass_arg: { arg: "--settings", value: "x" }
- write_file: { path: "/tmp/a", content: "b" }
`), &steps))

	require.Len(t, steps, 2)
	assert.Equal(t, "pass_arg", steps[0].Verb)
	assert.Equal(t, "--settings", steps[0].Args["arg"])
	assert.Equal(t, "write_file", steps[1].Verb)
}

func TestInjectStep_RejectsAnythingButExactlyOneVerb(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"two verbs", `- {pass_arg: {arg: a}, set_env: {name: b}}`},
		{"no verb", `- {}`},
		{"not a mapping", `- "just a string"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var steps []inject.Step

			assert.Error(t, yaml.Unmarshal([]byte(testCase.document), &steps))
		})
	}
}
