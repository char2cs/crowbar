package channel_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

const apiProvider = "id: api\nspawn:\n  cmd: api\n  interactive_required: true\nruntime:\n  transport: api\n"

func refused(
	code string,
	needles string,
) string {
	return "session:\n  resume: { arg: \"--resume {id}\" }\n  refused: { exit_code: " + code + ", needles: " + needles + " }\n"
}

func TestSessionRules_AResumeWithoutARecognisedRefusalIsAWarning(t *testing.T) {
	reportValue := validate(complete("session:\n  resume: { arg: \"--resume {id}\" }\n  persists: turn_start\n"))

	finding := findingFor(t, reportValue, "session.refusal_unrecognised")

	assert.Equal(t, report.SeverityWarning, finding.Severity)
	assert.True(t, reportValue.OK(), "a warning does not block the descriptor")
}

func TestSessionRules_AnAPIProvidersResumeWithoutARecognisedRefusalIsAnError(t *testing.T) {
	doc := apiProvider + "  api: { protocol: jsonrpc2, serve: [api, serve] }\nsession:\n  resume: { arg: \"--resume {id}\" }\n"

	finding := findingFor(t, validate([]byte(doc)), "session.refusal_unrecognised")

	assert.Equal(t, report.SeverityError, finding.Severity)
}

func TestSessionRules_AConnectionOnlyResumeIsRefusedByItsRPCRule(t *testing.T) {
	api := apiProvider + "  api: { protocol: jsonrpc2, delivery: stdio, format: ndjson, serve: [api, serve] }\n" +
		"events:\n  prompt:\n    resume:\n      - call: enter\n        send: { id: \"{session_id}\" }\n" +
		"    action:\n      - call: say\n        send: { id: \"{session_id}\", text: \"{text}\" }\n"

	finding := findingFor(t, validate([]byte(api)), "session.refusal_unrecognised")

	assert.Equal(t, "events.prompt.resume", finding.Path)
	assert.Equal(t, report.SeverityError, finding.Severity)
	assert.Positive(t, finding.Line)
	declared := validate([]byte(api + "session:\n  refused: { rpc_code: 4001, needles: [gone] }\n"))
	assert.NotContains(t, rulesOf(declared), "session.refusal_unrecognised")
	assert.NotContains(t, rulesOf(declared), "session.refused_exit")
}

func TestSessionRules_RefuseAnUnusableSession(t *testing.T) {
	cases := map[string]struct {
		yaml string
		rule string
		path string
	}{
		"resume without id":   {"session:\n  resume: { arg: \"--resume\" }\n", "session.resume_id", "session.resume.arg"},
		"assign without id":   {"session:\n  assign: { arg: \"--session-id\" }\n", "session.assign_id", "session.assign.arg"},
		"refused exit 0":      {refused("0", `["gone"]`), "session.refused_exit", "session.refused"},
		"no needles":          {refused("1", `[]`), "session.refused_needles", "session.refused"},
		"an empty needle":     {refused("1", `[""]`), "session.refused_needles", "session.refused"},
		"unknown persists":    {"session:\n  persists: turn_middle\n", "session.persists", "session.persists"},
		"resume, no persists": {"session:\n  resume: { arg: \"--resume {id}\" }\n", "session.persists_missing", "session.resume"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			finding := findingFor(t, validate(minimal(tc.yaml)), tc.rule)

			assert.Equal(t, tc.path, finding.Path)
			assert.Equal(t, report.SeverityError, finding.Severity)
			assert.Positive(t, finding.Line)
		})
	}
}

func TestSessionRules_AnAPIProvidersRefusalNamesItsRPCCode(t *testing.T) {
	api := apiProvider + "  api: { protocol: jsonrpc2, delivery: stdio, format: ndjson, serve: [api, serve] }\n"

	finding := findingFor(t, validate([]byte(api+refused("1", `["gone"]`))), "session.refused_rpc")

	assert.Equal(t, "session.refused", finding.Path)
	assert.Equal(t, report.SeverityError, finding.Severity)
	withCode := "session:\n  resume: { arg: \"--resume {id}\" }\n  refused: { exit_code: 1, rpc_code: -32600, needles: [gone] }\n"
	assert.NotContains(t, rulesOf(validate([]byte(api+withCode))), "session.refused_rpc")
}

func complete(extra string) []byte {
	return minimal(completeLifecycle + extra)
}

const completeLifecycle = `hooks_injection:
  - pass_arg: { arg: --hook, value: "{hook_curl} {hook_url}" }
events:
  session_start: { required: [session_id], in: SessionStart, map: { session_id: session_id } }
  user_prompt: { required: [session_id], in: UserPromptSubmit, map: { session_id: session_id, message: prompt } }
  turn_stop: { required: [session_id], in: Stop, map: { session_id: session_id, message: last_assistant_message } }
`
