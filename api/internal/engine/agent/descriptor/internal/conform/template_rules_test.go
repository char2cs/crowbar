package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestTemplateRules_AnUnknownTemplateVariableIsAnError(t *testing.T) {
	report := conform.Validate(minimal("mcp_injection:\n  - pass_arg: { arg: --dir, value: \"{cwd_jsno}\" }\n"))

	finding := findingFor(t, report, "template.unknown_var")

	assert.Equal(t, "mcp_injection[0].pass_arg.value", finding.Path)
	assert.Contains(t, finding.Message, "{cwd_jsno}")
	assert.Contains(t, finding.Hint, "cwd_json")
}

func TestTemplateRules_APermissionVariableIsKnown(t *testing.T) {
	report := conform.Validate(minimal("mcp_injection:\n  - pass_arg: { arg: --mode, value: \"{permission.level}\" }\n"))

	assert.NotContains(t, rulesOf(report), "template.unknown_var")
}

func TestTemplateRules_AnUnknownInjectVerbIsAnError(t *testing.T) {
	report := conform.Validate(minimal("context_inject:\n  - pass_flag: { arg: x }\n"))

	finding := findingFor(t, report, "inject.unknown_verb")

	assert.Equal(t, "context_inject[0]", finding.Path)
	assert.Contains(t, finding.Hint, "pass_arg, set_env or write_file")
}
