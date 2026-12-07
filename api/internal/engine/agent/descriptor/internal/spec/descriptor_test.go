package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func decodeDescriptor(
	t *testing.T,
	document string,
) (descriptor spec.Descriptor) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(document), &descriptor))
	return descriptor
}

const sampleDescriptor = `
id: acme
runtime:
  transport: hooks
  hooks:
    format: json
    require_payload_fields: [transcript_path]
events:
  session_start:
    in: SessionStart
    map: { session_id: session_id }
  permission:
    ask: PermissionRequest
    timeout_seconds: 270
    answers_into: answers
    reply: { allow: '{}' }
  observed_only:
    ask: Watched
    answerable: false
  compact_start:
    out: prompt
    send: { text: /compact }
`

func TestDescriptor_DecodesWithoutASchemaVersion(t *testing.T) {
	descriptor := decodeDescriptor(t, "id: acme\nschema_version: 3\n")

	assert.Equal(t, "acme", descriptor.ID)
}

func TestDescriptor_DeclaredEventsExcludesOutboundAndIsSorted(t *testing.T) {
	descriptor := decodeDescriptor(t, sampleDescriptor)

	assert.Equal(t, []string{"observed_only", "permission", "session_start"}, descriptor.DeclaredEvents())
}

func TestDescriptor_WireName(t *testing.T) {
	descriptor := decodeDescriptor(t, sampleDescriptor)
	testCases := []struct {
		canonical string
		want      string
	}{
		{"session_start", "SessionStart"},
		{"permission", "PermissionRequest"},
		{"compact_start", "prompt"},
		{"absent", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.canonical, func(t *testing.T) {
			assert.Equal(t, testCase.want, descriptor.WireName(testCase.canonical))
		})
	}
}

func TestDescriptor_HookFormatAndRequiredPayloadFields(t *testing.T) {
	descriptor := decodeDescriptor(t, sampleDescriptor)

	assert.Equal(t, "json", descriptor.HookFormat())
	assert.Equal(t, []string{"transcript_path"}, descriptor.RequiredPayloadFields())
}

func TestDescriptor_TransportFor(t *testing.T) {
	descriptor := decodeDescriptor(t, sampleDescriptor+"  per_event:\n    in: X\n    transport: api\n")
	testCases := []struct {
		name  string
		event string
		want  string
	}{
		{"runtime default", "session_start", "hooks"},
		{"per event wins", "per_event", "api"},
		{"undeclared event", "absent", "hooks"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, descriptor.TransportFor(testCase.event))
		})
	}
}
