package conform_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

const completeLifecycle = `hooks_injection:
  - pass_arg: { arg: --hook, value: "{hook_curl} {hook_url}" }
events:
  session_start: { required: [session_id], in: SessionStart, map: { session_id: session_id } }
  user_prompt: { required: [session_id], in: UserPromptSubmit, map: { session_id: session_id, message: prompt } }
  turn_stop: { required: [session_id], in: Stop, map: { session_id: session_id, message: last_assistant_message } }
`

func minimal(extra string) []byte {
	return []byte("id: mini\nspawn:\n  cmd: mini\n  interactive_required: true\nruntime:\n  transport: hooks\n  hooks: { format: json, delivery: http }\n" + extra)
}

func complete(extra string) []byte {
	return minimal(completeLifecycle + extra)
}

func findingFor(
	t *testing.T,
	report conform.Report,
	rule string,
) conform.Finding {
	t.Helper()
	index := slices.IndexFunc(report.Findings, func(finding conform.Finding) bool { return finding.Rule == rule })
	require.GreaterOrEqual(t, index, 0, "no %s finding in %+v", rule, report.Findings)
	return report.Findings[index]
}

func rulesOf(report conform.Report) (rules []string) {
	rules = make([]string, 0, len(report.Findings))
	for _, finding := range report.Findings {
		rules = append(rules, finding.Rule)
	}
	return rules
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

func TestValidate_ASyntaxErrorIsOneFindingWithItsLine(t *testing.T) {
	report := validate([]byte("id: x\nspawn: [\n"))

	finding := findingFor(t, report, "yaml.syntax")
	assert.Equal(t, conform.SeverityError, finding.Severity)
	assert.Positive(t, finding.Line)
	assert.False(t, report.OK())
}

func TestValidate_AnUnknownKeyIsAnErrorAtItsPath(t *testing.T) {
	doc := minimal("hooks_injecton:\n  - pass_arg: { arg: x }\n")

	finding := findingFor(t, validate(doc), "yaml.unknown_field")

	assert.Equal(t, "hooks_injecton", finding.Path)
	assert.Equal(t, lineOf(t, doc, "hooks_injecton:"), finding.Line)
}

func TestValidate_FindingsAreOrderedByLine(t *testing.T) {
	report := validate(minimal(
		"session:\n  resume: { arg: \"--resume\" }\nmcp_injection:\n  - pass_arg: { arg: \"{nope}\" }\n",
	))

	require.GreaterOrEqual(t, len(report.Findings), 2)
	for index := 1; index < len(report.Findings); index++ {
		assert.LessOrEqual(t, report.Findings[index-1].Line, report.Findings[index].Line)
	}
}

func TestValidate_ACleanReportSerialisesItsFindingsAsAnEmptyArray(t *testing.T) {
	doc := strings.Replace(string(complete("")), "events:\n", "events:\n  permission: { ask: PermissionRequest, map: { session_id: session_id } }\n", 1)
	report := validate([]byte(doc))
	require.Empty(t, report.Findings)

	encoded, err := json.Marshal(report)

	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"findings":[]`)
}

func validate(
	raw []byte,
) conform.Report {
	return conform.Validate(raw, svgicon.NewValidator())
}
