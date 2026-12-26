package mapping_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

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

const fixtureRoot = "../protocol/testdata/fixtures"

type declaredOrigin struct {
	prompts []descriptor.InjectedPromptSpec
}

func (o declaredOrigin) MatchInjectedPrompt(prompt string) (
	generic descriptor.InjectedPromptSpec,
	matched bool,
) {
	body := strings.TrimLeft(prompt, " \t\r\n")
	if body == "" {
		return descriptor.InjectedPromptSpec{}, false
	}
	inner := unwrapped(body)
	for _, p := range o.prompts {
		if !opens(p, body) && !opens(p, inner) {
			continue
		}
		if p.Kind != "" {
			return p, true
		}
		if !matched {
			generic, matched = p, true
		}
	}
	return generic, matched
}

func opens(
	p descriptor.InjectedPromptSpec,
	text string,
) bool {
	if text == "" {
		return false
	}
	if p.Needle != "" {
		return strings.HasPrefix(text, p.Needle)
	}
	return p.Match.Matches(text)
}

func unwrapped(body string) string {
	end := strings.IndexByte(body, '>')
	if end < 0 || !strings.HasPrefix(body, "<") {
		return ""
	}
	if strings.ContainsAny(body[:end], "\r\n") {
		return ""
	}
	return strings.TrimLeft(body[end+1:], " \t\r\n")
}

func fixturePayload(
	t *testing.T,
	d *descriptor.Descriptor,
	provider string,
	channel descriptor.Channel,
	event string,
	fixture string,
) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtureRoot, provider, fixture))
	require.NoError(t, err)
	if channel != descriptor.ChannelAPI {
		return raw
	}
	var frame map[string]any
	require.NoError(t, json.Unmarshal(raw, &frame))
	params, ok := frame["params"].(map[string]any)
	require.True(t, ok, fixture)
	method, _ := frame["method"].(string)
	if block := d.Events[event].API; block != nil {
		for k, v := range block.ByWire[method] {
			params[k] = v
		}
	}
	payload, err := json.Marshal(params)
	require.NoError(t, err)
	return payload
}

func goldenCases(
	t *testing.T,
	provider string,
) (
	cases map[string]json.RawMessage,
) {
	t.Helper()
	golden, err := os.ReadFile(filepath.Join("testdata", "inbound", provider+".json"))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(golden, &cases))
	return cases
}

func encodedOutcome(
	event modelcanonical.Event,
	err error,
) []byte {
	if err != nil {
		out, _ := json.Marshal(map[string]string{"error": err.Error()})
		return out
	}
	out, _ := json.Marshal(event)
	return out
}

func assertGolden(
	t *testing.T,
	provider string,
) {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), provider, nil)
	require.NoError(t, err)
	inbound := mapping.NewInbound(d, declaredOrigin{prompts: d.InjectedPrompts})
	for key, want := range goldenCases(t, provider) {
		t.Run(key, func(t *testing.T) {
			parts := strings.SplitN(key, "/", 4)
			channel := descriptor.Channel(parts[1])
			payload := fixturePayload(t, d, provider, channel, parts[2], parts[3])

			event, err := inbound.Parse(parts[2], payload, channel)

			assert.JSONEq(t, string(want), string(encodedOutcome(event, err)))
		})
	}
}

func TestInbound_EveryRecordedFixtureYieldsTheDevelopCanonicalEvent(t *testing.T) {
	for _, provider := range []string{"claude", "codex"} {
		t.Run(provider, func(t *testing.T) {
			assertGolden(t, provider)
		})
	}
}
