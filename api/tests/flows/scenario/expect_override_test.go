package scenario_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const overrideScenario = `id: UF-THR-03
surfaces: [api]
variants: [steady, engine-kill9-prompt]
when:
  - id: prompt
    post: {action: thread.send, expect: {status: 409, variants: {engine-kill9-prompt: {status: 200}}}}
then:
  - get: {action: thread.get, expect: {state: idle, variants: {steady: {state: busy}}}}
`

func replaceOnce(
	text string,
	from string,
	to string,
) string {
	return strings.Replace(text, from, to, 1)
}

func TestScenarioExpectOverrides(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(string) string
		wantErr error
	}{
		{name: "listed variants", mutate: func(s string) string { return s }},
		{name: "unlisted variant", mutate: func(s string) string { return replaceOnce(s, "variants: {steady", "variants: {provider-hang") }, wantErr: scenario.ErrUnlistedVariant},
		{name: "override not a mapping", mutate: func(s string) string {
			return replaceOnce(s, "engine-kill9-prompt: {status: 200}", "engine-kill9-prompt: 200")
		}, wantErr: scenario.ErrBadOverride},
		{name: "variants not a mapping", mutate: func(s string) string {
			return replaceOnce(s, "variants: {engine-kill9-prompt: {status: 200}}", "variants: 3")
		}, wantErr: scenario.ErrBadOverride},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scenario.Parse([]byte(tc.mutate(overrideScenario)))
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestCallExpectFor(t *testing.T) {
	call := scenario.Call{Expect: map[string]any{
		"status":   409,
		"variants": map[string]any{"engine-kill9-prompt": map[string]any{"status": 200}},
	}}
	tests := []struct {
		name    string
		call    scenario.Call
		variant scenario.Variant
		want    map[string]any
	}{
		{name: "the override wins", call: call, variant: "engine-kill9-prompt", want: map[string]any{"status": 200}},
		{name: "other variants keep the base", call: call, variant: scenario.VariantSteady, want: map[string]any{"status": 409}},
		{name: "no expect", call: scenario.Call{}, variant: scenario.VariantSteady},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.call.ExpectFor(tc.variant))
		})
	}
}

func TestScenarioForVariantResolvesStepsAndChecks(t *testing.T) {
	parsed, err := scenario.Parse([]byte(overrideScenario))
	require.NoError(t, err)
	resolved := parsed.ForVariant("engine-kill9-prompt", daemon.V1)
	require.Equal(t, map[string]any{"status": 200}, resolved.When[0].Post.Expect)
	require.Equal(t, map[string]any{"state": "idle"}, resolved.Then[0].Get.Expect)
	require.Contains(t, parsed.When[0].Post.Expect, "variants")
}
