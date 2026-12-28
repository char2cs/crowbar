package contract

import "errors"

var ErrUnknownKind = errors.New("script: unknown step kind")

type Kind string

const (
	KindText        Kind = "text"
	KindEcho        Kind = "echo"
	KindReason      Kind = "reason"
	KindSleep       Kind = "sleep"
	KindHang        Kind = "hang"
	KindHold        Kind = "hold"
	KindGarbage     Kind = "garbage"
	KindPost        Kind = "post"
	KindTool        Kind = "tool"
	KindAsk         Kind = "ask"
	KindElicit      Kind = "elicit"
	KindSubagent    Kind = "subagent"
	KindPlan        Kind = "plan"
	KindPlanStep    Kind = "plan-step"
	KindTelemetry   Kind = "telemetry"
	KindDiff        Kind = "diff"
	KindCompact     Kind = "compact"
	KindRepeat      Kind = "repeat"
	KindSlowExit    Kind = "slow-exit"
	KindLoseSession Kind = "lose-session"
	KindStop        Kind = "stop"
	KindFail        Kind = "fail"
	KindScreen      Kind = "screen"
	KindExit        Kind = "exit"
	KindMCP         Kind = "mcp"
	KindReceipt     Kind = "receipt"
	KindRefuse      Kind = "refuse-launch"
	KindDraft       Kind = "draft"
	KindJoin        Kind = "join"
	KindIgnore      Kind = "ignore"
	KindQuitStop    Kind = "quit-stop"
	KindRetry       Kind = "retry"
	KindRelease     Kind = "release"
)
