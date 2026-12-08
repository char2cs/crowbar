package spawn_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const apiProbe = "  args: ['--base']\n" +
	"runtime:\n  transport: api\n  api:\n    serve: [probe, serve, '--seg', '{segid}']\n    attach: [probe, resume, '{session_id}']\n" +
	"config_injection:\n  - pass_arg: { arg: -c, value: cfg }\n" +
	"hooks_injection:\n  - pass_arg: { arg: -c, value: hooks }\n"

func modelStep() []spawn.Step {
	return []spawn.Step{{Verb: "pass_arg", Args: map[string]any{"arg": "--model", "value": "m"}}}
}

func TestAPIServeArgv(t *testing.T) {
	argv, declared := spawn.APIServeArgv(probe(t, apiProbe), model.TemplateCtx{Segid: "SEG"}, modelStep())

	assert.True(t, declared)
	assert.Equal(t, []string{"probe", "serve", "--seg", "SEG", "-c", "cfg", "--model", "m"}, argv)
}

func TestAPIAttachArgv(t *testing.T) {
	argv, declared := spawn.APIAttachArgv(probe(t, apiProbe), model.TemplateCtx{Session: "sess-1"}, modelStep())

	assert.True(t, declared)
	assert.Equal(t, []string{"probe", "--base", "resume", "sess-1", "-c", "cfg", "-c", "hooks", "--model", "m"}, argv)
}

func TestAPIArgv_AbsentForAHooksOnlyDescriptor(t *testing.T) {
	d := probe(t, "")

	_, serve := spawn.APIServeArgv(d, model.TemplateCtx{}, nil)
	_, attach := spawn.APIAttachArgv(d, model.TemplateCtx{}, nil)

	assert.False(t, serve)
	assert.False(t, attach)
}

func TestAPIArgv_AnUnknownVerbIsAbsent(t *testing.T) {
	d := probe(t, apiProbe)
	bad := []spawn.Step{{Verb: "telepathy"}}

	_, serve := spawn.APIServeArgv(d, model.TemplateCtx{}, bad)
	_, attach := spawn.APIAttachArgv(d, model.TemplateCtx{}, bad)

	assert.False(t, serve)
	assert.False(t, attach)
}
