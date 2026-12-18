package codex_test

import (
	"context"
	"io"
	"sort"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
	"github.com/stretchr/testify/require"
)

func TestConnectionIgnoresNoise(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{name: "not json", line: "plain text"},
		{name: "blank", line: "   "},
		{name: "notification", line: `{"jsonrpc":"2.0","method":"initialized"}`},
		{name: "response nobody waits for", line: `{"jsonrpc":"2.0","id":"nobody","result":{}}`},
		{name: "numeric response nobody waits for", line: `{"jsonrpc":"2.0","id":99,"result":{}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, "steps: [{do: text, text: hi}]\n")
			r.write(tc.line)
			r.begin()
			require.NotEmpty(t, r.thread)
		})
	}
}

func TestConnectionExitsWithTheScriptsCode(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{name: "default code", source: "steps: [{do: exit}]\n", want: 1},
		{name: "chosen code", source: "steps: [{do: exit, code: 7}]\n", want: 7},
		{name: "zero", source: "steps: [{do: exit, code: 0}]\n", want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			r.startTurn("go")
			var exit *port.ExitError
			require.ErrorAs(t, r.waitDone(), &exit)
			require.Equal(t, tc.want, exit.Code)
		})
	}
}

func TestConnectionSlowExit(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantPause []int
	}{
		{name: "exits at once", source: "steps: [{do: text, text: hi, stream: false}]\n"},
		{name: "waits before it exits", source: "steps: [{do: slow-exit, ms: 4000}]\n", wantPause: []int{4000}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			r.turn("go")
			require.NoError(t, r.finish())
			require.Equal(t, tc.wantPause, r.pauses.recorded())
		})
	}
}

func TestHandlerRefusesAPayloadOfAnotherKind(t *testing.T) {
	tests := []struct {
		name string
		step sequence.Step
	}{
		{name: "text with an echo payload", step: sequence.Step{Kind: stepkind.KindText, Action: &utter.Echo{}}},
		{name: "text without a payload", step: sequence.Step{Kind: stepkind.KindText}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := startPlan(t, script.Script{Steps: []sequence.Step{tc.step}}, port.NewFileSessions(t.TempDir()))
			r.begin()
			r.startTurn("go")
			require.Error(t, r.waitDone())
		})
	}
}

func TestTurnKeepsTheOrderTheScriptWrote(t *testing.T) {
	r := start(t, "steps: [{do: text, text: BEFORE-TOOL}, {do: tool, name: Bash, kind: execute, target: ORDER-CHECK}, {do: text, text: AFTER-TOOL}]\n")
	r.begin()
	messages := r.turn("speak, work, speak")
	require.Equal(t, []string{
		"turn/started",
		"item/started:userMessage",
		"item/completed:userMessage",
		"item/started:agentMessage",
		"item/agentMessage/delta",
		"item/completed:agentMessage",
		"item/started:commandExecution",
		"item/completed:commandExecution",
		"item/started:agentMessage",
		"item/agentMessage/delta",
		"item/completed:agentMessage",
		"thread/status/changed",
		"turn/completed",
	}, trace(messages))
	require.Equal(t, "AFTER-TOOL", at(completion(messages), "items", 0, "text"))
}

func TestTurnEchoesThePromptIntoTheUserMessage(t *testing.T) {
	r := start(t, "steps: [{do: text, text: ok}]\n")
	r.begin()
	messages := r.turn("speak, work, speak")
	user := items(messages, "item/started", "userMessage")[0]
	require.Equal(t, "speak, work, speak", at(user, "content", 0, "text"))
	requireShape(t, "user message", user, fixtureParams(t, "item_started.json")["item"])
}

func TestTurnClosesWithAnIdleThreadBeforeItsCompletion(t *testing.T) {
	r := start(t, "steps: [{do: text, text: ok}]\n")
	r.begin()
	messages := r.turn("go")
	names := trace(messages)
	require.Equal(t, []string{"thread/status/changed", "turn/completed"}, names[len(names)-2:])
	require.Equal(t, map[string]any{"type": "idle"}, find(messages, "thread/status/changed").Params["status"])
	requireShape(t, "completed", find(messages, "turn/completed").Params, fixtureParams(t, "turn_completed.json"))
}

func TestTurnFailureKeepsTheRecordedWireShape(t *testing.T) {
	r := start(t, "steps: [{do: fail, reason: unauthorized, kind: '401'}]\n")
	r.begin()
	requireShape(t, "failed", find(r.turn("go"), "turn/completed").Params, fixtureParams(t, "turn_completed.failed.unauthorized.json"))
}

func TestTurnsRunOneAfterAnother(t *testing.T) {
	r := start(t, "steps: [{do: echo}]\n")
	r.begin()
	first := r.turn("one")
	second := r.turn("two")
	require.Equal(t, "one", at(completion(first), "items", 0, "text"))
	require.Equal(t, "two", at(completion(second), "items", 0, "text"))
	require.NotEqual(t, completion(first)["id"], completion(second)["id"])
}

func TestInterruptReachesOnlyTheTurnItNames(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	r.begin()
	first := r.startTurn("one")
	second := r.startTurn("two")
	r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": first})
	require.Equal(t, first, at(r.untilCompleted().Params, "turn", "id"))
	r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": second})
	ended := r.untilCompleted()
	require.Equal(t, second, at(ended.Params, "turn", "id"))
	require.Equal(t, "interrupted", at(ended.Params, "turn", "status"))
}

func TestInterruptAfterTheTurnEndedIsHarmless(t *testing.T) {
	r := start(t, "steps: [{do: text, text: ok}]\n")
	r.begin()
	turnID := r.startTurn("go")
	r.collect()
	require.Nil(t, r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": turnID}).Error)
	require.Nil(t, r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": turnID}).Error)
}

func TestPlayAsk(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		decision     string
		wantReasons  []string
		wantStatuses []string
	}{
		{
			name:         "one approval accepted",
			source:       "steps: [{do: ask, message: Bash, tool_name: Bash, tool_target: make deploy}]\n",
			decision:     "accept",
			wantReasons:  []string{"Bash"},
			wantStatuses: []string{"completed"},
		},
		{
			name:         "one approval declined",
			source:       "steps: [{do: ask, message: Bash, tool_name: Bash, tool_target: make deploy}]\n",
			decision:     "decline",
			wantReasons:  []string{"Bash"},
			wantStatuses: []string{"declined"},
		},
		{
			name:         "three pending at once",
			source:       "steps: [{do: ask, parallel: 3, message: Bash, tool_name: Bash, tool_target: make}]\n",
			decision:     "accept",
			wantReasons:  []string{"Bash (1)", "Bash (2)", "Bash (3)"},
			wantStatuses: []string{"completed", "completed", "completed"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.decision = tc.decision
			r.begin()
			messages := r.turn("go")
			require.Equal(t, tc.wantReasons, approvalReasons(messages))
			require.Equal(t, tc.wantStatuses, completedStatuses(messages))
		})
	}
}

func TestPlayAskNamesTheMCPServer(t *testing.T) {
	r := start(t, "steps: [{do: ask, message: Allow, tool_name: search, mcp_server: docs}]\n")
	r.begin()
	messages := r.turn("go")
	require.Len(t, items(messages, "item/started", "mcpToolCall"), 1)
	require.Equal(t, "docs", items(messages, "item/started", "mcpToolCall")[0]["server"])
}

func TestPlayElicit(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantMode string
	}{
		{name: "form by default", source: "steps: [{do: elicit, message: Details, mcp_server: docs, schema: {type: object}}]\n", wantMode: "form"},
		{name: "named mode", source: "steps: [{do: elicit, message: Open, mcp_server: docs, mode: url}]\n", wantMode: "url"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			request := find(messages, "mcpServer/elicitation/request")
			require.Equal(t, tc.wantMode, request.Params["mode"])
			require.Equal(t, "docs", request.Params["serverName"])
			require.Equal(t, r.thread, request.Params["threadId"])
			require.Equal(t, "completed", completion(messages)["status"])
		})
	}
}

func approvalReasons(
	messages []message,
) (
	reasons []string,
) {
	for _, received := range messages {
		if received.Method == "item/commandExecution/requestApproval" {
			reasons = append(reasons, text(received.Params["reason"]))
		}
	}
	sort.Strings(reasons)
	return reasons
}

func completedStatuses(
	messages []message,
) (
	statuses []string,
) {
	for _, item := range items(messages, "item/completed", "commandExecution") {
		statuses = append(statuses, text(item["status"]))
	}
	return statuses
}

func TestPlayControlEndsTheTurn(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		wantStatus  string
		wantInfo    any
		wantDetails any
		wantText    any
	}{
		{name: "stop completes with the last text", source: "steps: [{do: text, text: kept}, {do: stop}]\n", wantStatus: "completed", wantText: "kept"},
		{name: "stop replaces the reply", source: "steps: [{do: text, text: kept}, {do: stop, message: other}]\n", wantStatus: "completed", wantText: "other"},
		{name: "stop interrupted", source: "steps: [{do: text, text: kept}, {do: stop, status: interrupted}]\n", wantStatus: "interrupted"},
		{name: "stop failed", source: "steps: [{do: stop, status: failed}]\n", wantStatus: "failed"},
		{name: "stop with an unknown status completes", source: "steps: [{do: stop, status: abandoned}]\n", wantStatus: "completed"},
		{name: "steps after a stop never play", source: "steps: [{do: stop}, {do: text, text: late}]\n", wantStatus: "completed"},
		{
			name:        "fail with an http status",
			source:      "steps: [{do: fail, reason: Not signed in, kind: '401', detail: login first}]\n",
			wantStatus:  "failed",
			wantInfo:    map[string]any{"httpConnectionFailed": map[string]any{"httpStatusCode": float64(401)}},
			wantDetails: "login first",
		},
		{
			name:       "fail with a named error",
			source:     "steps: [{do: fail, reason: limit, kind: usageLimitExceeded}]\n",
			wantStatus: "failed",
			wantInfo:   "usageLimitExceeded",
		},
		{
			name:       "fail without a reason",
			source:     "steps: [{do: fail}]\n",
			wantStatus: "failed",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			ended := completion(messages)
			require.Equal(t, tc.wantStatus, ended["status"])
			require.Equal(t, tc.wantInfo, at(ended["error"], "codexErrorInfo"))
			require.Equal(t, tc.wantDetails, at(ended["error"], "additionalDetails"))
			require.Equal(t, tc.wantText, at(ended, "items", 0, "text"))
		})
	}
}

func TestPlayControlHangEndsOnInterrupt(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		hanging      string
		wantMessages int
	}{
		{name: "hang", source: "steps: [{do: text, text: before}, {do: hang}, {do: text, text: never}]\n", hanging: "item/completed:agentMessage", wantMessages: 1},
		{name: "held compaction", source: "steps: [{do: compact, hold: true}]\n", hanging: "item/started:contextCompaction"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			turnID := r.startTurn("go")
			messages := r.awaitTrace(tc.hanging)
			r.call("turn/interrupt", map[string]any{"threadId": r.thread, "turnId": turnID})
			messages = append(messages, r.collect()...)
			require.Equal(t, "interrupted", completion(messages)["status"])
			require.Empty(t, completion(messages)["items"])
			require.Len(t, items(messages, "item/completed", "agentMessage"), tc.wantMessages)
		})
	}
}

func TestPlayControlSleepPaces(t *testing.T) {
	r := start(t, "steps: [{do: sleep, ms: 500}, {do: sleep, ms: 0}, {do: sleep, ms: 20}]\n")
	r.begin()
	r.turn("go")
	require.Equal(t, []int{500, 20}, r.pauses.recorded())
}

func TestPlayControlRepeat(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{name: "three times", source: "steps: [{do: repeat, times: 3, steps: [{do: text, text: r}]}]\n", want: 3},
		{name: "once by default", source: "steps: [{do: repeat, steps: [{do: text, text: r}]}]\n", want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			require.Len(t, items(r.turn("go"), "item/completed", "agentMessage"), tc.want)
		})
	}
}

func TestPlayControlLoseSession(t *testing.T) {
	r := start(t, "steps: [{do: text, text: hi}, {do: lose-session}]\n")
	r.begin()
	r.turn("go")
	reply := r.call("thread/resume", map[string]any{"threadId": r.thread})
	require.EqualValues(t, -32600, reply.Error["code"])
	require.Contains(t, reply.Error["message"], "no rollout found for thread id "+r.thread)
}

func TestPlayPlan(t *testing.T) {
	r := start(t, "steps: [{do: plan, message: Plan, steps: [{text: a, status: completed}, {text: b, status: in_progress}, {text: c, status: pending}, {text: d}]}]\n")
	r.begin()
	update := find(r.turn("go"), "turn/plan/updated")
	require.Equal(t, "Plan", update.Params["explanation"])
	require.Equal(t, []any{
		map[string]any{"step": "a", "status": "completed"},
		map[string]any{"step": "b", "status": "inProgress"},
		map[string]any{"step": "c", "status": "pending"},
		map[string]any{"step": "d", "status": "pending"},
	}, update.Params["plan"])
	requireShape(t, "plan", update.Params, fixtureParams(t, "turn_plan_updated.json"))
}

func TestPlayDiff(t *testing.T) {
	r := start(t, "steps: [{do: diff, text: 'diff --git a b'}]\n")
	r.begin()
	update := find(r.turn("go"), "turn/diff/updated")
	require.Equal(t, "diff --git a b", update.Params["diff"])
	requireShape(t, "diff", update.Params, fixtureParams(t, "turn_diff_updated.schema.json"))
}

func TestPlayTelemetry(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantUsage  bool
		wantLimits bool
	}{
		{
			name:       "tokens, context and limits",
			source:     "steps: [{do: telemetry, input_tokens: 80000, output_tokens: 4200, context: {used_tokens: 80000, capacity_tokens: 200000}, rate_limits: {five_hour: {used_percent: 35, resets_at: 1795000000}, seven_day: {used_percent: 12, resets_at: 1795400000}}}]\n",
			wantUsage:  true,
			wantLimits: true,
		},
		{name: "tokens only", source: "steps: [{do: telemetry, input_tokens: 5}]\n", wantUsage: true},
		{name: "limits only", source: "steps: [{do: telemetry, rate_limits: {five_hour: {used_percent: 1, resets_at: 2}}}]\n", wantLimits: true},
		{name: "nothing to report", source: "steps: [{do: telemetry, model: {id: m}}]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			usage := find(messages, "thread/tokenUsage/updated")
			limits := find(messages, "account/rateLimits/updated")
			require.Equal(t, tc.wantUsage, usage.Method != "")
			require.Equal(t, tc.wantLimits, limits.Method != "")
		})
	}
}

func TestPlayTelemetryKeepsTheRecordedWireShape(t *testing.T) {
	r := start(t, "steps: [{do: telemetry, input_tokens: 5, output_tokens: 2, context: {used_tokens: 7, capacity_tokens: 100}, rate_limits: {five_hour: {used_percent: 1, resets_at: 2}}}]\n")
	r.begin()
	messages := r.turn("go")
	requireShape(t, "usage", find(messages, "thread/tokenUsage/updated").Params, fixtureParams(t, "thread_tokenUsage_updated.json"))
	requireShape(t, "limits", find(messages, "account/rateLimits/updated").Params, fixtureParams(t, "account_rateLimits_updated.json"))
}

func TestPlayTelemetryValues(t *testing.T) {
	r := start(t, "steps: [{do: telemetry, input_tokens: 80000, output_tokens: 4200, context: {used_tokens: 81000, capacity_tokens: 200000}, rate_limits: {five_hour: {used_percent: 35, resets_at: 7}, seven_day: {used_percent: 12, resets_at: 9}}}]\n")
	r.begin()
	messages := r.turn("go")
	usage := find(messages, "thread/tokenUsage/updated").Params["tokenUsage"]
	require.EqualValues(t, 84200, at(usage, "total", "totalTokens"))
	require.EqualValues(t, 80000, at(usage, "total", "inputTokens"))
	require.EqualValues(t, 4200, at(usage, "total", "outputTokens"))
	require.EqualValues(t, 81000, at(usage, "last", "totalTokens"))
	require.EqualValues(t, 200000, at(usage, "modelContextWindow"))
	limits := find(messages, "account/rateLimits/updated").Params["rateLimits"]
	require.EqualValues(t, 35, at(limits, "primary", "usedPercent"))
	require.EqualValues(t, 300, at(limits, "primary", "windowDurationMins"))
	require.EqualValues(t, 9, at(limits, "secondary", "resetsAt"))
	require.EqualValues(t, 10080, at(limits, "secondary", "windowDurationMins"))
}

func TestPlayCompact(t *testing.T) {
	r := start(t, "steps: [{do: compact, ms: 800}, {do: text, text: Compacted., stream: false}]\n")
	r.begin()
	messages := r.turn("go")
	require.Equal(t, []string{"item/started:contextCompaction", "item/completed:contextCompaction", "item/started:agentMessage", "item/completed:agentMessage"}, playedItems(messages))
	require.Equal(t, []int{800}, r.pauses.recorded())
	requireShape(t, "compaction", items(messages, "item/started", "contextCompaction")[0], fixtureParams(t, "item_started.contextCompaction.json")["item"])
}

func childMessages(
	messages []message,
	thread string,
) (
	own []message,
) {
	for _, received := range messages {
		if received.Params["threadId"] == thread {
			own = append(own, received)
		}
	}
	return own
}

func TestPlaySubagent(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantPath   string
		wantStatus any
		wantText   any
	}{
		{
			name:       "runs its steps on its own thread and ends with its result",
			source:     "steps: [{do: subagent, id: kid, title: pong, result: Done, steps: [{do: text, text: inner}]}]\n",
			wantPath:   "/root/pong",
			wantStatus: "completed",
			wantText:   "Done",
		},
		{
			name:       "its last text is the result when none is named",
			source:     "steps: [{do: subagent, id: kid, steps: [{do: text, text: inner}]}]\n",
			wantPath:   "/root",
			wantStatus: "completed",
			wantText:   "inner",
		},
		{
			name:       "failed",
			source:     "steps: [{do: subagent, id: kid, title: x, status: failed, result: broke}]\n",
			wantPath:   "/root/x",
			wantStatus: "failed",
		},
		{
			name:       "interrupted",
			source:     "steps: [{do: subagent, id: kid, title: x, status: interrupted}]\n",
			wantPath:   "/root/x",
			wantStatus: "interrupted",
		},
		{
			name:       "stopped from inside",
			source:     "steps: [{do: subagent, id: kid, title: x, steps: [{do: stop, status: interrupted}]}]\n",
			wantPath:   "/root/x",
			wantStatus: "interrupted",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			started := items(messages, "item/started", "subAgentActivity")
			require.Len(t, started, 1)
			require.Equal(t, tc.wantPath, started[0]["agentPath"])
			require.Equal(t, "kid", started[0]["agentThreadId"])
			requireShape(t, "subagent", started[0], fixtureParams(t, "item_started.subAgentActivity.json")["item"])
			child := childMessages(messages, "kid")
			require.Equal(t, "turn/started", child[0].Method)
			ended := at(find(child, "turn/completed").Params, "turn")
			require.Equal(t, tc.wantStatus, at(ended, "status"))
			require.Equal(t, tc.wantText, at(ended, "items", 0, "text"))
			require.Equal(t, "completed", completion(messages)["status"])
		})
	}
}

func TestPlaySubagentLeftOpenNeverEnds(t *testing.T) {
	r := start(t, "steps: [{do: subagent, id: kid, title: x, status: open}]\n")
	r.begin()
	messages := r.turn("go")
	require.NotContains(t, trace(childMessages(messages, "kid")), "turn/completed")
	require.Contains(t, trace(childMessages(messages, "kid")), "turn/started")
}

func TestPlayText(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantTrace  []string
		wantDeltas []string
		wantPauses []int
	}{
		{
			name:       "streams in chunks then records the whole text",
			source:     "steps: [{do: text, text: 'hello world', chunk: 5, every_ms: 7}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta", "item/agentMessage/delta", "item/agentMessage/delta", "item/completed:agentMessage"},
			wantDeltas: []string{"hello", " worl", "d"},
			wantPauses: []int{7, 7, 7},
		},
		{
			name:       "default chunk and pace",
			source:     "steps: [{do: text, text: short}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta", "item/completed:agentMessage"},
			wantDeltas: []string{"short"},
			wantPauses: []int{25},
		},
		{
			name:      "recorded without streaming",
			source:    "steps: [{do: text, text: whole, stream: false}]\n",
			wantTrace: []string{"item/started:agentMessage", "item/completed:agentMessage"},
		},
		{
			name:       "a live stream that is never recorded",
			source:     "steps: [{do: text, text: live, complete: false}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta"},
			wantDeltas: []string{"live"},
			wantPauses: []int{25},
		},
		{
			name:       "echoes the prompt behind a prefix",
			source:     "steps: [{do: echo, prefix: 'E:'}]\n",
			wantTrace:  []string{"item/started:agentMessage", "item/agentMessage/delta", "item/completed:agentMessage"},
			wantDeltas: []string{"E:go"},
			wantPauses: []int{25},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			require.Equal(t, tc.wantTrace, playedItems(messages))
			require.Equal(t, tc.wantDeltas, deltasOf(messages))
			require.Equal(t, tc.wantPauses, r.pauses.recorded())
		})
	}
}

func TestPlayTextKeepsItsIdentityAndPhase(t *testing.T) {
	r := start(t, "steps: [{do: text, text: done, message_id: msg-1, phase: commentary}]\n")
	r.begin()
	messages := r.turn("go")
	recorded := items(messages, "item/completed", "agentMessage")
	require.Equal(t, "msg-1", recorded[0]["id"])
	require.Equal(t, "commentary", recorded[0]["phase"])
	require.Equal(t, "done", recorded[0]["text"])
	requireShape(t, "agentMessage", recorded[0], fixtureParams(t, "item_completed.agentMessage-schema.json")["item"])
}

func TestPlayTextSplitsOnCharactersNotBytes(t *testing.T) {
	r := start(t, "steps: [{do: text, text: 'héllo wörld', chunk: 2}]\n")
	r.begin()
	require.Equal(t, []string{"hé", "ll", "o ", "wö", "rl", "d"}, deltasOf(r.turn("go")))
}

func TestPlayReason(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantTrace []string
	}{
		{
			name:      "summary part, deltas, then the closed item",
			source:    "steps: [{do: reason, text: think, chunk: 3}]\n",
			wantTrace: []string{"item/started:reasoning", "item/reasoning/summaryPartAdded", "item/reasoning/summaryTextDelta", "item/reasoning/summaryTextDelta", "item/completed:reasoning"},
		},
		{
			name:      "not streamed",
			source:    "steps: [{do: reason, text: think, stream: false}]\n",
			wantTrace: []string{"item/started:reasoning", "item/completed:reasoning"},
		},
		{
			name:      "never closed",
			source:    "steps: [{do: reason, text: think, chunk: 3, complete: false}]\n",
			wantTrace: []string{"item/started:reasoning", "item/reasoning/summaryPartAdded", "item/reasoning/summaryTextDelta", "item/reasoning/summaryTextDelta"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			require.Equal(t, tc.wantTrace, playedItems(messages))
		})
	}
}

func playedItems(
	messages []message,
) (
	played []string,
) {
	for _, entry := range trace(messages) {
		isItem := strings.HasPrefix(entry, "item/")
		isUser := strings.HasSuffix(entry, ":userMessage")
		if isItem && !isUser {
			played = append(played, entry)
		}
	}
	return played
}

func deltasOf(
	messages []message,
) (
	deltas []string,
) {
	for _, received := range messages {
		if received.Method == "item/agentMessage/delta" {
			deltas = append(deltas, text(received.Params["delta"]))
		}
	}
	return deltas
}

func TestPlayToolEnds(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		decision   string
		wantTrace  []string
		wantStatus string
		wantExit   any
	}{
		{
			name:       "completes",
			source:     "steps: [{do: tool, name: Bash, target: ls, output: files, exit_code: 0}]\n",
			wantTrace:  []string{"item/started:commandExecution", "item/completed:commandExecution"},
			wantStatus: "completed",
			wantExit:   float64(0),
		},
		{
			name:       "fails",
			source:     "steps: [{do: tool, name: Bash, target: ls, status: fail, error: boom}]\n",
			wantTrace:  []string{"item/started:commandExecution", "item/completed:commandExecution"},
			wantStatus: "failed",
			wantExit:   float64(1),
		},
		{
			name:       "left open",
			source:     "steps: [{do: tool, name: Bash, target: ls, status: open}]\n",
			wantTrace:  []string{"item/started:commandExecution"},
			wantStatus: "inProgress",
		},
		{
			name:       "approved",
			source:     "steps: [{do: tool, name: Bash, target: ls, ask: {message: run}}]\n",
			decision:   "accept",
			wantTrace:  []string{"item/started:commandExecution", "item/commandExecution/requestApproval", "item/completed:commandExecution"},
			wantStatus: "completed",
			wantExit:   float64(0),
		},
		{
			name:       "declined",
			source:     "steps: [{do: tool, name: Bash, target: ls, ask: {message: run}}]\n",
			decision:   "decline",
			wantTrace:  []string{"item/started:commandExecution", "item/commandExecution/requestApproval", "item/completed:commandExecution"},
			wantStatus: "declined",
		},
		{
			name:       "file change approval",
			source:     "steps: [{do: tool, name: Edit, kind: edit, target: a.go, patch: p, ask: {message: edit}}]\n",
			decision:   "decline",
			wantTrace:  []string{"item/started:fileChange", "item/fileChange/requestApproval", "item/completed:fileChange"},
			wantStatus: "declined",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.decision = tc.decision
			r.begin()
			messages := r.turn("go")
			require.Equal(t, tc.wantTrace, playedItems(messages))
			last := lastItem(messages)
			require.Equal(t, tc.wantStatus, last["status"])
			require.Equal(t, tc.wantExit, last["exitCode"])
		})
	}
}

func TestPlayToolStreamsOutputBeforeItCloses(t *testing.T) {
	r := start(t, "steps: [{do: tool, name: Bash, output_stream: \"line one\\nline two\\n\", ms: 40, output_lines: 2}]\n")
	r.begin()
	messages := r.turn("go")
	require.Equal(t, []string{"item/started:commandExecution", "item/commandExecution/outputDelta", "item/completed:commandExecution"}, playedItems(messages))
	require.Equal(t, "line one\nline two\n", find(messages, "item/commandExecution/outputDelta").Params["delta"])
	require.Equal(t, "[00001] build step 1 of 2: ok\n[00002] build step 2 of 2: ok\n", lastItem(messages)["aggregatedOutput"])
	require.Equal(t, []int{40}, r.pauses.recorded()[1:])
}

func TestPlayToolApprovalOffersTheSuggestions(t *testing.T) {
	r := start(t, "steps: [{do: tool, name: Bash, target: make, ask: {message: deploy, suggestions: [{type: setMode, mode: trusted}]}}]\n")
	r.begin()
	request := find(r.turn("go"), "item/commandExecution/requestApproval")
	require.Equal(t, "deploy", request.Params["reason"])
	require.Equal(t, "make", request.Params["command"])
	require.Equal(t, []any{"accept", map[string]any{"type": "setMode", "mode": "trusted"}, "cancel"}, request.Params["availableDecisions"])
}

func lastItem(
	messages []message,
) (
	last map[string]any,
) {
	for _, received := range messages {
		item, isItem := received.Params["item"].(map[string]any)
		if isItem && item["type"] != "userMessage" {
			last = item
		}
	}
	return last
}

func TestApprovalVerdict(t *testing.T) {
	tests := []struct {
		name       string
		answer     any
		wantStatus string
	}{
		{name: "accept", answer: map[string]any{"decision": "accept"}, wantStatus: "completed"},
		{name: "accept for the session", answer: map[string]any{"decision": "acceptForSession"}, wantStatus: "completed"},
		{name: "accept with an amendment", answer: map[string]any{"decision": map[string]any{"acceptWithExecpolicyAmendment": map[string]any{"execpolicy_amendment": []any{"curl"}}}}, wantStatus: "completed"},
		{name: "decline", answer: map[string]any{"decision": "decline"}, wantStatus: "declined"},
		{name: "cancel", answer: map[string]any{"decision": "cancel"}, wantStatus: "declined"},
		{name: "no decision", answer: map[string]any{}, wantStatus: "declined"},
		{name: "not an object", answer: "nope", wantStatus: "declined"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, "steps: [{do: tool, name: Bash, target: ls, ask: {message: run}}]\n")
			r.answer = tc.answer
			r.begin()
			ended := items(r.turn("go"), "item/completed", "commandExecution")
			require.Equal(t, tc.wantStatus, ended[0]["status"])
		})
	}
}

func TestApprovalRequestShape(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		method      string
		fixture     string
		wantMissing []string
	}{
		{
			name:    "command",
			source:  "steps: [{do: tool, name: Bash, target: 'curl x', ask: {message: net}}]\n",
			method:  "item/commandExecution/requestApproval",
			fixture: "item_commandExecution_requestApproval.json",
		},
		{
			name:        "file change",
			source:      "steps: [{do: tool, name: Edit, kind: edit, target: a.go, ask: {message: write}}]\n",
			method:      "item/fileChange/requestApproval",
			fixture:     "item_fileChange_requestApproval.json",
			wantMissing: []string{"command", "availableDecisions"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			request := find(r.turn("go"), tc.method)
			requireShape(t, "request", request.Params, fixtureParams(t, tc.fixture))
			requireAbsent(t, request.Params, tc.wantMissing)
		})
	}
}

func requireAbsent(
	t *testing.T,
	params map[string]any,
	keys []string,
) {
	t.Helper()
	for _, key := range keys {
		require.NotContains(t, params, key)
	}
}

func TestSpeechChunking(t *testing.T) {
	long := strings.Repeat("a", 50)
	tests := []struct {
		name       string
		source     string
		prompt     string
		wantDeltas []string
	}{
		{name: "default chunk splits long text", source: "steps: [{do: text, text: " + long + "}]\n", prompt: "go", wantDeltas: []string{long[:24], long[24:48], long[48:]}},
		{name: "negative chunk falls back", source: "steps: [{do: text, text: abc, chunk: -4}]\n", prompt: "go", wantDeltas: []string{"abc"}},
		{name: "chunk of one", source: "steps: [{do: text, text: abc, chunk: 1}]\n", prompt: "go", wantDeltas: []string{"a", "b", "c"}},
		{name: "chunk larger than the text", source: "steps: [{do: text, text: abc, chunk: 99}]\n", prompt: "go", wantDeltas: []string{"abc"}},
		{name: "empty echo streams nothing", source: "steps: [{do: echo}]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			require.Equal(t, tc.wantDeltas, deltasOf(r.turn(tc.prompt)))
		})
	}
}

func TestToolItemsKeepTheRecordedWireShape(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		itemType    string
		startedFile string
		endedFile   string
	}{
		{
			name:        "command",
			source:      "steps: [{do: tool, name: Bash, kind: read, target: 'cat a', output: x}]\n",
			itemType:    "commandExecution",
			startedFile: "item_started.commandExecution.json",
			endedFile:   "item_completed.commandExecution.json",
		},
		{
			name:        "file change",
			source:      "steps: [{do: tool, name: Edit, kind: edit, target: a.go, edit_before: a, edit_after: b}]\n",
			itemType:    "fileChange",
			startedFile: "item_started.fileChange.json",
			endedFile:   "item_completed.fileChange.json",
		},
		{
			name:        "mcp call",
			source:      "steps: [{do: tool, name: shout, kind: mcp, mcp_server: echo, mcp_tool: shout, input: {text: hi}, result: HI}]\n",
			itemType:    "mcpToolCall",
			startedFile: "item_started.mcpToolCall.json",
			endedFile:   "item_completed.mcpToolCall.json",
		},
		{
			name:        "spawned agent",
			source:      "steps: [{do: tool, name: Task, kind: subagent, title: go, spawns_scope: kid}]\n",
			itemType:    "collabAgentToolCall",
			startedFile: "item_started.collabAgentToolCall.json",
			endedFile:   "item_completed.collabAgentToolCall.json",
		},
		{
			name:        "waited agent",
			source:      "steps: [{do: tool, name: Wait, kind: meta, addresses_scope: kid}]\n",
			itemType:    "collabAgentToolCall",
			startedFile: "item_started.collabAgentToolCall.json",
			endedFile:   "item_completed.collabAgentToolCall.wait.json",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			started := items(messages, "item/started", tc.itemType)
			ended := items(messages, "item/completed", tc.itemType)
			require.Len(t, started, 1)
			require.Len(t, ended, 1)
			requireShape(t, "started", started[0], fixtureParams(t, tc.startedFile)["item"])
			requireShape(t, "completed", ended[0], fixtureParams(t, tc.endedFile)["item"])
		})
	}
}

func TestToolItemFields(t *testing.T) {
	tests := []struct {
		name   string
		source string
		path   []any
		want   any
	}{
		{name: "read action", source: "steps: [{do: tool, name: Read, kind: read, target: a.go}]\n", path: []any{"commandActions", 0, "type"}, want: "read"},
		{name: "command is the target", source: "steps: [{do: tool, name: Read, kind: read, target: a.go}]\n", path: []any{"command"}, want: "a.go"},
		{name: "search action", source: "steps: [{do: tool, name: Grep, kind: search, target: needle}]\n", path: []any{"commandActions", 0, "type"}, want: "search"},
		{name: "other kinds are unknown actions", source: "steps: [{do: tool, name: Bash, kind: execute, target: ls}]\n", path: []any{"commandActions", 0, "type"}, want: "unknown"},
		{name: "shell reference becomes the process id", source: "steps: [{do: tool, name: Bash, spawns_shell: shell-1}]\n", path: []any{"processId"}, want: "shell-1"},
		{name: "command falls back to the tool name", source: "steps: [{do: tool, name: Bash}]\n", path: []any{"command"}, want: "Bash"},
		{
			name:   "generated patch",
			source: "steps: [{do: tool, name: Edit, kind: edit, target: n.txt, patch_lines: 2}]\n",
			path:   []any{"changes", 0, "diff"},
			want:   "--- /dev/null\n+++ b/n.txt\n@@ -0,0 +1,2 @@\n+generated line 1 of 2\n+generated line 2 of 2\n",
		},
		{name: "edit before and after", source: "steps: [{do: tool, name: Edit, kind: edit, target: n.txt, edit_before: old, edit_after: new}]\n", path: []any{"changes", 0, "diff"}, want: "-old\n+new\n"},
		{name: "file change path", source: "steps: [{do: tool, name: Edit, kind: edit, target: n.txt}]\n", path: []any{"changes", 0, "path"}, want: "n.txt"},
		{name: "web fetch type", source: "steps: [{do: tool, name: WebFetch, kind: fetch, target: 'http://x'}]\n", path: []any{"type"}, want: "webSearch"},
		{name: "web fetch query", source: "steps: [{do: tool, name: WebFetch, kind: fetch, target: 'http://x'}]\n", path: []any{"query"}, want: "http://x"},
		{name: "failed mcp call status", source: "steps: [{do: tool, name: m, kind: mcp, mcp_server: docs, status: fail, error: nope}]\n", path: []any{"status"}, want: "failed"},
		{name: "failed mcp call error", source: "steps: [{do: tool, name: m, kind: mcp, mcp_server: docs, status: fail, error: nope}]\n", path: []any{"error", "message"}, want: "nope"},
		{name: "mcp tool defaults to the name", source: "steps: [{do: tool, name: search, mcp_server: docs}]\n", path: []any{"tool"}, want: "search"},
		{name: "mcp result text", source: "steps: [{do: tool, name: search, mcp_server: docs, result: found}]\n", path: []any{"result", "content", 0, "text"}, want: "found"},
		{name: "declined agent call reads as failed", source: "steps: [{do: tool, name: Task, kind: subagent, ask: {message: go}}]\n", path: []any{"status"}, want: "failed"},
		{name: "spawn receivers appear when it completes", source: "steps: [{do: tool, name: Task, kind: subagent, spawns_scope: kid}]\n", path: []any{"receiverThreadIds", 0}, want: "kid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.decision = "decline"
			r.begin()
			require.Equal(t, tc.want, at(lastItem(r.turn("go")), tc.path...))
		})
	}
}

func TestTurnEndFailureInfo(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantInfo any
	}{
		{name: "no kind", source: "steps: [{do: fail, reason: why}]\n", wantInfo: nil},
		{name: "http status", source: "steps: [{do: fail, reason: why, kind: '429'}]\n", wantInfo: map[string]any{"httpConnectionFailed": map[string]any{"httpStatusCode": float64(429)}}},
		{name: "named kind", source: "steps: [{do: fail, reason: why, kind: serverOverloaded}]\n", wantInfo: "serverOverloaded"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, tc.source)
			r.begin()
			failure := completion(r.turn("go"))["error"]
			require.Equal(t, "why", at(failure, "message"))
			require.Equal(t, tc.wantInfo, at(failure, "codexErrorInfo"))
		})
	}
}

func TestTurnScopesEveryNotification(t *testing.T) {
	r := start(t, "steps: [{do: text, text: hi}, {do: tool, name: Bash}]\n")
	r.begin()
	messages := r.turn("go")
	turnID := completion(messages)["id"]
	threadOnly := map[string]bool{"turn/started": true, "thread/status/changed": true, "turn/completed": true}
	for _, received := range messages {
		require.Equal(t, r.thread, received.Params["threadId"], received.Method)
		if threadOnly[received.Method] {
			require.NotContains(t, received.Params, "turnId", received.Method)
			continue
		}
		require.Equal(t, turnID, received.Params["turnId"], received.Method)
	}
}

func TestTurnReplyIsTheLastTopLevelText(t *testing.T) {
	r := start(t, "steps: [{do: text, text: first}, {do: text, text: second}]\n")
	r.begin()
	closing := at(completion(r.turn("go")), "items", 0)
	require.Equal(t, "second", at(closing, "text"))
	require.Equal(t, "final_answer", at(closing, "phase"))
}

func TestTurnWithoutTextClosesWithoutItems(t *testing.T) {
	r := start(t, "steps: [{do: tool, name: Bash}]\n")
	r.begin()
	require.Empty(t, completion(r.turn("go"))["items"])
}

func TestCallsRouteEachAnswerToItsRequest(t *testing.T) {
	r := start(t, "steps: [{do: ask, parallel: 2, message: Bash, tool_name: Bash, tool_target: make}]\n")
	r.begin()
	r.startTurn("go")
	var requests []message
	for len(requests) < 2 {
		received := r.next()
		if received.Method == "item/commandExecution/requestApproval" {
			requests = append(requests, received)
		}
	}
	r.respond(requests[1].ID, map[string]any{"decision": "decline"})
	r.respond(requests[0].ID, map[string]any{"decision": "accept"})
	statuses := map[any]any{}
	for len(statuses) < 2 {
		received := r.next()
		if received.Method == "item/completed" {
			statuses[at(received.Params, "item", "id")] = at(received.Params, "item", "status")
		}
	}
	require.Equal(t, "completed", statuses[requests[0].Params["itemId"]])
	require.Equal(t, "declined", statuses[requests[1].Params["itemId"]])
}

func TestFrameRefusesParamsOfTheWrongShape(t *testing.T) {
	methods := []string{"thread/start", "thread/resume", "turn/start", "turn/interrupt", "thread/compact/start"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			r := start(t, "steps: [{do: hang}]\n")
			reply := r.call(method, "oops")
			require.EqualValues(t, -32602, reply.Error["code"])
			require.Empty(t, reply.Result)
		})
	}
}

func TestFrameWithoutParamsIsServed(t *testing.T) {
	r := start(t, "steps: [{do: hang}]\n")
	r.write(`{"jsonrpc":"2.0","id":"bare","method":"thread/start"}`)
	reply := r.next()
	require.Equal(t, `"bare"`, string(reply.ID))
	require.NotEmpty(t, reply.Result["thread"])
}

func TestLinesAreReadWhole(t *testing.T) {
	tests := []struct {
		name  string
		write func(r *rig)
	}{
		{
			name: "a line far longer than a scanner token",
			write: func(r *rig) {
				r.write(`{"jsonrpc":"2.0","id":"big","method":"thread/start","params":{"cwd":"` + strings.Repeat("x", 300_000) + `"}}`)
			},
		},
		{
			name: "a last line without a line break",
			write: func(r *rig) {
				_, err := io.WriteString(r.input, `{"jsonrpc":"2.0","id":"big","method":"thread/start"}`)
				require.NoError(t, err)
				require.NoError(t, r.input.Close())
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := start(t, "steps: [{do: hang}]\n")
			tc.write(r)
			reply := r.next()
			require.Equal(t, `"big"`, string(reply.ID))
			require.NotEmpty(t, reply.Result["thread"])
		})
	}
}

func TestWireSpeaksJSONRPC2(t *testing.T) {
	r := start(t, "steps: [{do: garbage, event: weird}]\n")
	r.begin()
	messages := r.turn("go")
	for _, received := range messages {
		if received.Raw == "" {
			require.Equal(t, "2.0", received.JSONRPC, received.Method)
		}
	}
	require.Contains(t, trace(messages), "weird")
}

func TestWireDeliversRawLinesVerbatim(t *testing.T) {
	r := start(t, "steps: [{do: garbage, event: tool_post, raw: '{oops'}]\n")
	r.begin()
	messages := r.turn("go")
	var raws []string
	for _, received := range messages {
		if received.Raw != "" {
			raws = append(raws, received.Raw)
		}
	}
	require.Equal(t, []string{"{oops"}, raws)
}

type brokenWriter struct{}

func (brokenWriter) Write(
	_ []byte,
) (
	n int,
	err error,
) {
	return 0, io.ErrClosedPipe
}

func TestWireWriteFailureEndsTheServer(t *testing.T) {
	plan, err := script.Parse([]byte("steps: [{do: hang}]\n"))
	require.NoError(t, err)
	server, err := codex.New(plan, port.SystemPacer, port.Sequence("id"), port.NewFileSessions(t.TempDir()))
	require.NoError(t, err)
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	require.ErrorIs(t, server.Serve(context.Background(), input, brokenWriter{}), io.ErrClosedPipe)
}
