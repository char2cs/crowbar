package inject_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestInjectSteps_DecodeAsAYAMLList(t *testing.T) {
	testCases := []struct {
		name     string
		document string
		want     int
	}{
		{"absent", "id: x\n", 0},
		{"null", "hooks_injection: null\n", 0},
		{"two steps", "hooks_injection:\n  - set_env: { name: A }\n  - pass_arg: { arg: b }\n", 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			descriptor := decodeDescriptor(t, testCase.document)

			assert.Len(t, descriptor.HooksInjection, testCase.want)
		})
	}
}

func TestInjectSteps_RejectAnythingButAList(t *testing.T) {
	testCases := []struct {
		name     string
		document string
	}{
		{"a mapping", "hooks_injection: { set_env: { name: A } }\n"},
		{"a scalar", "hooks_injection: nope\n"},
		{"a bad step", "hooks_injection:\n  - set_env: { name: A }\n  - {}\n"},
		{"two verbs", "hooks_injection:\n  - { set_env: { name: A }, pass_arg: { arg: b } }\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var descriptor spec.Descriptor

			assert.Error(t, yaml.Unmarshal([]byte(testCase.document), &descriptor))
		})
	}
}

func decodeDescriptor(
	t *testing.T,
	document string,
) (descriptor spec.Descriptor) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(document), &descriptor))
	return descriptor
}
