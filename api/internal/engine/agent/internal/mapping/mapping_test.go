package mapping_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func TestFieldAndSelectWalkPaths(t *testing.T) {
	doc := map[string]any{"a": map[string]any{"b": "deep"}}
	tests := []struct {
		name string
		path string
		want any
	}{
		{"nested", "a.b", "deep"},
		{"missing", "a.c", nil},
		{"through scalar", "a.b.c", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, mapping.Field(doc, tc.path))
		})
	}
	assert.Equal(t, []any{"deep"}, mapping.Select([]any{doc}, "a.b"))
	assert.Nil(t, mapping.Select([]any{doc}, ""))
}

func TestScalarCapturedAndMatch(t *testing.T) {
	doc := map[string]any{"id": "x-1", "kind": "turn"}
	got, ok := mapping.Scalar(doc, descriptor.Paths("id"))
	assert.True(t, ok)
	assert.Equal(t, "x-1", got)
	text, _, found := mapping.Captured(doc, descriptor.Paths("id"))
	assert.True(t, found)
	assert.Equal(t, "x-1", text)
	_, _, found = mapping.Captured(doc, descriptor.Paths("absent"))
	assert.False(t, found)
	assert.True(t, mapping.Match(doc, map[string][]string{"kind": {"turn"}}))
	assert.False(t, mapping.Match(doc, map[string][]string{"kind": {"other"}}))
}

func TestSubstituteAndExpandTree(t *testing.T) {
	values := map[string]string{"name": "crow"}
	assert.Equal(t, "hi crow", mapping.Substitute("hi {name}", values))
	tree := map[string]any{"who": "{name}"}
	assert.Equal(t, map[string]any{"who": "crow"}, mapping.ExpandTree(tree, values, mapping.OutboundLiterals{}))
}

func TestConstructorsBuildFromADescriptor(t *testing.T) {
	d := loadCodex(t)
	tests := []struct {
		name string
		got  any
	}{
		{"answer renderer", mapping.NewAnswerRenderer(d)},
		{"inbound", mapping.NewInbound(d, nil)},
		{"outbound", mapping.NewOutbound(d)},
		{"outbound routing", mapping.NewOutboundRouting(d)},
		{"telemetry parser", mapping.NewTelemetryParser(d)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotNil(t, tc.got)
		})
	}
	assert.NotPanics(t, func() { mapping.TelemetryOnSurface(d, "no-such-surface") })
}
