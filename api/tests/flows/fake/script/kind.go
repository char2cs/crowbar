package script

import (
	"errors"
	"fmt"
)

var ErrUnknownKind = errors.New("script: unknown step kind")

type Kind string

const (
	KindText        Kind = "text"
	KindEcho        Kind = "echo"
	KindReason      Kind = "reason"
	KindSleep       Kind = "sleep"
	KindHang        Kind = "hang"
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

func (k Kind) payload() (
	action Action,
	err error,
) {
	build, known := payloads()[k]
	if !known {
		return nil, fmt.Errorf("resolve kind %q: %w", string(k), ErrUnknownKind)
	}
	return build(), nil
}

func payloads() map[Kind]func() Action {
	return map[Kind]func() Action{
		KindText:        func() Action { return &Text{} },
		KindEcho:        func() Action { return &Echo{} },
		KindReason:      func() Action { return &Text{} },
		KindSleep:       func() Action { return &Sleep{} },
		KindHang:        func() Action { return nil },
		KindGarbage:     func() Action { return &Garbage{} },
		KindPost:        func() Action { return &Post{} },
		KindTool:        func() Action { return &Tool{} },
		KindAsk:         func() Action { return &Ask{} },
		KindElicit:      func() Action { return &Elicit{} },
		KindSubagent:    func() Action { return &Subagent{} },
		KindPlan:        func() Action { return &Plan{} },
		KindPlanStep:    func() Action { return &PlanStep{} },
		KindTelemetry:   func() Action { return &Telemetry{} },
		KindDiff:        func() Action { return &Diff{} },
		KindCompact:     func() Action { return &Compact{} },
		KindRepeat:      func() Action { return &Repeat{} },
		KindSlowExit:    func() Action { return &Sleep{} },
		KindLoseSession: func() Action { return nil },
		KindStop:        func() Action { return &Stop{} },
		KindFail:        func() Action { return &Fail{} },
		KindScreen:      func() Action { return &Screen{} },
		KindExit:        func() Action { return &Exit{} },
		KindMCP:         func() Action { return &MCP{} },
		KindReceipt:     func() Action { return &Receipt{} },
		KindRefuse:      func() Action { return nil },
		KindDraft:       func() Action { return &Draft{} },
		KindJoin:        func() Action { return nil },
		KindIgnore:      func() Action { return nil },
		KindQuitStop:    func() Action { return &QuitStop{} },
		KindRetry:       func() Action { return &Retry{} },
		KindRelease:     func() Action { return &Release{} },
	}
}
