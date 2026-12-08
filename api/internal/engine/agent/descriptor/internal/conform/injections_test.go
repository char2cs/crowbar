package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestInjections_EveryArgvFieldIsCheckedAtItsOwnPath(t *testing.T) {
	cases := map[string]struct {
		yaml string
		path string
	}{
		"session resume":    {"session:\n  resume: { arg: \"--resume {id} {oops}\" }\n  persists: turn_start\n", "session.resume.arg"},
		"session assign":    {"session:\n  assign: { arg: \"--session {id} {oops}\" }\n", "session.assign.arg"},
		"config injection":  {"config_injection:\n  - set_env: { name: A, value: \"{oops}\" }\n", "config_injection[0].set_env.value"},
		"context injection": {"context_inject:\n  - pass_arg: { arg: a, value: \"{oops}\" }\n", "context_inject[0].pass_arg.value"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			finding := findingFor(t, conform.Validate(minimal(tc.yaml)), "template.unknown_var")

			assert.Equal(t, tc.path, finding.Path)
		})
	}
}

func TestInjections_TheSpawnAndRuntimeArgvsAreCheckedByIndex(t *testing.T) {
	cases := map[string]struct {
		doc  string
		path string
	}{
		"spawn args": {
			"id: mini\nspawn:\n  cmd: mini\n  interactive_required: true\n  args: [ok, \"{oops}\"]\nruntime:\n  transport: hooks\n  hooks: { format: json, delivery: http }\n",
			"spawn.args[1]",
		},
		"api serve": {
			apiProvider + "  api: { protocol: jsonrpc2, delivery: stdio, format: ndjson, serve: [api, \"{oops}\"], handshake: { call: hi } }\n",
			"runtime.api.serve[1]",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			finding := findingFor(t, conform.Validate([]byte(tc.doc)), "template.unknown_var")

			assert.Equal(t, tc.path, finding.Path)
		})
	}
}

func TestInjections_StepsOfEveryInjectionAreVisitedInANameOrder(t *testing.T) {
	doc := minimal("mcp_injection:\n  - pass_arg: { arg: a, value: \"{one}\" }\ncontext_inject:\n  - pass_arg: { arg: b, value: \"{two}\" }\n")

	paths := []string{}
	for _, finding := range conform.Validate(doc).Findings {
		if finding.Rule == "template.unknown_var" {
			paths = append(paths, finding.Path)
		}
	}

	assert.ElementsMatch(t, []string{"mcp_injection[0].pass_arg.value", "context_inject[0].pass_arg.value"}, paths)
}

func TestInjections_ANonTextArgumentIsNotAnArgvField(t *testing.T) {
	doc := minimal("context_inject:\n  - pass_arg: { arg: a, value: 7 }\n")

	assert.NotContains(t, rulesOf(conform.Validate(doc)), "template.unknown_var")
}
