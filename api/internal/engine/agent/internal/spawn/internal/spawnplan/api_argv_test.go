package spawnplan_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"

	"github.com/stretchr/testify/assert"
)

const apiProbe = "  args: ['--base']\n" +
	"runtime:\n  transport: api\n  api:\n    serve: [probe, serve, '--seg', '{segid}']\n    attach: [probe, resume, '{session_id}']\n" +
	"config_injection:\n  - pass_arg: { arg: -c, value: cfg }\n" +
	"hooks_injection:\n  - pass_arg: { arg: -c, value: hooks }\n"

func modelStep() []spawn.Step {
	return []spawn.Step{{Verb: "pass_arg", Args: map[string]any{"arg": "--model", "value": "m"}}}
}

func TestAPIServeArgv(t *testing.T) {
	ctx := template.Values{Segid: "SEG", Tools: mcpspec.Injection{Args: []string{"-c", "tools"}}}

	argv, declared := spawnplan.APIServeArgv(probe(t, apiProbe), ctx, modelStep())

	assert.True(t, declared)
	assert.Equal(t, []string{"probe", "serve", "--seg", "SEG", "-c", "cfg", "-c", "tools", "--model", "m"}, argv)
}

func TestAPIAttachArgv(t *testing.T) {
	ctx := template.Values{Session: "sess-1", Tools: mcpspec.Injection{Args: []string{"-c", "tools"}}}

	argv, declared := spawnplan.APIAttachArgv(probe(t, apiProbe), ctx, modelStep())

	assert.True(t, declared)
	assert.Equal(t, []string{"probe", "--base", "resume", "sess-1", "-c", "cfg", "-c", "hooks", "-c", "tools", "--model", "m"}, argv)
}

func TestAPIArgv_AbsentForAHooksOnlyDescriptor(t *testing.T) {
	d := probe(t, "")

	_, serve := spawnplan.APIServeArgv(d, template.Values{}, nil)
	_, attach := spawnplan.APIAttachArgv(d, template.Values{}, nil)

	assert.False(t, serve)
	assert.False(t, attach)
}

func TestAPIArgv_AnUnknownVerbIsAbsent(t *testing.T) {
	d := probe(t, apiProbe)
	bad := []spawn.Step{{Verb: "telepathy"}}

	_, serve := spawnplan.APIServeArgv(d, template.Values{}, bad)
	_, attach := spawnplan.APIAttachArgv(d, template.Values{}, bad)

	assert.False(t, serve)
	assert.False(t, attach)
}
