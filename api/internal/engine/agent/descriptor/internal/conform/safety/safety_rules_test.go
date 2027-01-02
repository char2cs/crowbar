package safety_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

func TestSafetyRules_AShellAsTheCommandIsAnError(t *testing.T) {
	reportValue := validate([]byte(strings.Replace(string(complete("")), "cmd: mini", "cmd: /bin/sh", 1)))

	finding := findingFor(t, reportValue, "argv.shell")

	assert.Equal(t, "spawn.cmd", finding.Path)
	assert.Equal(t, report.SeverityError, finding.Severity)
}

func TestSafetyRules_AShellWithAFixedScriptIsOnlyAWarning(t *testing.T) {
	doc := minimal(
		"hooks_injection:\n  - set_env: { name: H, value: \"{hook_curl} {hook_url}\" }\n" +
			"events:\n  session_start: { in: s, map: { session_id: s } }\n" +
			"  user_prompt: { in: u, map: { session_id: s, message: p } }\n" +
			"  turn_stop: { in: t, map: { session_id: s, message: m } }\n",
	)
	reportValue := validate([]byte(strings.Replace(string(doc), "cmd: mini", "cmd: sh\n  args: [\"-c\", \"exec cat\"]", 1)))

	finding := findingFor(t, reportValue, "argv.shell")

	assert.Equal(t, report.SeverityWarning, finding.Severity)
	assert.True(t, reportValue.OK(), "%+v", reportValue.Findings)
}

func TestSafetyRules_AUserValueInACurlHookCommandIsAnError(t *testing.T) {
	summary := validate(complete(
		"context_inject:\n  - pass_arg: { arg: -c, value: 'x=\"{hook_curl} {hook_url}/a?cwd={cwd}\"' }\n",
	))

	finding := findingFor(t, summary, "hooks.unsafe_placeholder")

	assert.Equal(t, "context_inject[0].pass_arg.value", finding.Path)
	assert.Contains(t, finding.Message, "{cwd}")
}

func TestSafetyRules_TheCurlHookPlaceholdersAreAccepted(t *testing.T) {
	summary := validate(complete(
		"context_inject:\n  - pass_arg: { arg: -c, value: 'x=\"{hook_curl} {hook_url}/a -H s:{segid}:{provider} {scope_flags}\" y={cwd_json}' }\n",
	))

	assert.True(t, summary.OK(), "%+v", summary.Findings)
}

func TestSafetyRules_TheRelayHookWiringIsRefusedWithTheReplacement(t *testing.T) {
	reportValue := validate(complete(
		"context_inject:\n  - pass_arg: { arg: -c, value: 'x=\"{crowbar_hook} hook tool_pre --segment {segid}\"' }\n",
	))

	finding := findingFor(t, reportValue, "hooks.relay_retired")

	assert.Equal(t, report.SeverityError, finding.Severity)
	assert.Equal(t, "context_inject[0].pass_arg.value", finding.Path)
	assert.Equal(t, "post hooks to {hook_url}/<event> (HTTP) or through {hook_curl}", finding.Hint)
	assert.NotContains(t, rulesOf(reportValue), "template.unknown_var", "one cause, one finding")
}

func TestSafetyRules_ShellSyntaxInAnArgvIsAWarning(t *testing.T) {
	doc := strings.Replace(string(complete("")), "interactive_required: true", "interactive_required: true\n  args: [\"--dir=$(pwd)\"]", 1)

	finding := findingFor(t, validate([]byte(doc)), "argv.shell_syntax")

	assert.Equal(t, "spawn.args[0]", finding.Path)
	assert.Equal(t, report.SeverityWarning, finding.Severity)
}

func TestSafetyRules_AnEnvNameThatIsNotOneIsAnError(t *testing.T) {
	doc := strings.Replace(string(complete("")), "interactive_required: true", "interactive_required: true\n  env: { clear: [\"A=B; rm -rf\"] }", 1)

	finding := findingFor(t, validate([]byte(doc)), "env.name")

	assert.Equal(t, "spawn.env.clear[0]", finding.Path)
}

func TestSafetyRules_AnUnsafeIconIsAWarningAtTheIcon(t *testing.T) {
	doc := complete(`icon: '<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>'` + "\n")
	reportValue := validate(doc)

	finding := findingFor(t, reportValue, "icon.unsafe")

	assert.Equal(t, report.SeverityWarning, finding.Severity)
	assert.Equal(t, "icon", finding.Path)
	assert.Equal(t, lineOf(t, doc, "icon:"), finding.Line)
	assert.Contains(t, finding.Message, "onload")
	assert.NotEmpty(t, finding.Hint)
	assert.True(t, reportValue.OK(), "an unsafe icon never blocks its provider: %+v", reportValue.Findings)
}

func validate(
	raw []byte,
) report.Summary {
	return conform.Validate(raw, svgicon.NewValidator())
}

func complete(extra string) []byte {
	return minimal(completeLifecycle + extra)
}

func lineOf(
	t *testing.T,
	raw []byte,
	prefix string,
) int {
	t.Helper()
	for index, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, prefix) {
			return index + 1
		}
	}
	t.Fatalf("no line starts with %q", prefix)
	return 0
}

func findingFor(
	t *testing.T,
	reportValue report.Summary,
	rule string,
) report.Finding {
	t.Helper()
	index := slices.IndexFunc(reportValue.Findings, func(finding report.Finding) bool { return finding.Rule == rule })
	require.GreaterOrEqual(t, index, 0, "no %s finding in %+v", rule, reportValue.Findings)
	return reportValue.Findings[index]
}

func minimal(extra string) []byte {
	return []byte("id: mini\nspawn:\n  cmd: mini\n  interactive_required: true\nruntime:\n  transport: hooks\n  hooks: { format: json, delivery: http }\n" + extra)
}

func rulesOf(summary report.Summary) (rules []string) {
	rules = make([]string, 0, len(summary.Findings))
	for _, finding := range summary.Findings {
		rules = append(rules, finding.Rule)
	}
	return rules
}

const completeLifecycle = `hooks_injection:
  - pass_arg: { arg: --hook, value: "{hook_curl} {hook_url}" }
events:
  session_start: { required: [session_id], in: SessionStart, map: { session_id: session_id } }
  user_prompt: { required: [session_id], in: UserPromptSubmit, map: { session_id: session_id, message: prompt } }
  turn_stop: { required: [session_id], in: Stop, map: { session_id: session_id, message: last_assistant_message } }
`
