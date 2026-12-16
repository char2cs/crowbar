package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	KindUserMessage   Kind = "user_message"
	KindTurnStarted   Kind = "turn_started"
	KindPromptSettled Kind = "prompt_settled"
	KindSessionBound  Kind = "session_bound"
	KindSessionLost   Kind = "session_lost"
	KindMarker        Kind = "marker"
	KindRunnerStarted Kind = "runner_started"
	KindRunnerExited  Kind = "runner_exited"
	KindTurnEnded     Kind = "turn_ended"
	KindTurnFailed    Kind = "turn_failed"
	KindAssistantText Kind = "assistant_text"
	KindReasoning     Kind = "reasoning"
	KindToolCall      Kind = "tool_call"
	KindAsk           Kind = "ask"
	KindAskResolved   Kind = "ask_resolved"
	KindSubagent      Kind = "subagent"
	KindPlan          Kind = "plan"
)

var ErrMalformedRow = errors.New("ledger: malformed row")

var ErrUnreadableRow = problem.New(problem.Unavailable, "ledger: unreadable row")

func NewRow[B any](
	kind Kind,
	turnID,
	scope string,
	body B,
) (
	Row,
	error,
) {
	raw, err := json.Marshal(body)
	if err != nil {
		return Row{}, fmt.Errorf("ledger: new row: %s: %w", kind, err)
	}
	return Row{Kind: kind, TurnID: turnID, Scope: scope, Body: raw}, nil
}

func DecodeBody[B any](r Row) (
	body B,
	err error,
) {
	if err = json.Unmarshal(r.Body, &body); err != nil {
		return body, fmt.Errorf("ledger: decode %s body: %w", r.Kind, err)
	}
	return body, nil
}

func rowChecker(kind Kind) (
	func(Row) error,
	bool,
) {
	switch string(kind) {
	case string(KindUserMessage):
		return checkUserMessage, true
	case string(KindTurnStarted):
		return checkTurnStarted, true
	case string(KindPromptSettled):
		return checkBody[PromptSettled], true
	case string(KindSessionBound):
		return checkSessionBound, true
	case string(KindSessionLost):
		return checkSessionLost, true
	case string(KindMarker):
		return checkMarker, true
	case string(KindRunnerStarted):
		return checkRunnerStarted, true
	case string(KindRunnerExited):
		return checkRunnerExited, true
	case string(KindTurnEnded):
		return checkTurnEnded, true
	case string(KindTurnFailed):
		return checkTurnFailed, true
	}
	return payloadChecker(kind)
}

func payloadChecker(kind Kind) (
	func(Row) error,
	bool,
) {
	switch string(kind) {
	case string(KindAssistantText):
		return checkAssistantText, true
	case string(KindReasoning):
		return checkReasoning, true
	case string(KindToolCall):
		return checkToolCall, true
	case string(KindAsk):
		return checkAsk, true
	case string(KindAskResolved):
		return checkAskResolved, true
	case string(KindSubagent):
		return checkSubagent, true
	case string(KindPlan):
		return checkPlan, true
	case string(KindMove):
		return checkMove, true
	case string(KindShell):
		return checkShell, true
	}
	return nil, false
}

func checkUserMessage(r Row) error {
	return checkTurnNamed(r, func(UserMessage) bool { return true })
}

func checkTurnStarted(r Row) error {
	return checkTurnNamed(r, func(TurnStarted) bool { return true })
}

func checkSessionLost(r Row) error {
	return checkNamed(r, func(b SessionLost) bool { return b.Provider != "" && b.SessionID != "" })
}

func checkMarker(r Row) error {
	return checkNamed(r, func(b Marker) bool { return isMarkerKind(b.Kind) })
}

func checkRunnerStarted(r Row) error {
	return checkNamed(r, func(b RunnerStarted) bool { return b.RunnerID != "" && b.Provider != "" })
}

func checkRunnerExited(r Row) error {
	return checkNamed(r, func(b RunnerExited) bool { return b.RunnerID != "" && b.Reason != "" })
}

func checkTurnEnded(r Row) error {
	return checkTurnNamed(r, func(b TurnEnded) bool {
		return b.Status == string(TurnStatusDone) || b.Status == string(TurnStatusInterrupted)
	})
}

func checkTurnFailed(r Row) error {
	return checkTurnNamed(r, func(b TurnFailed) bool { return b.Reason != "" })
}

func checkAssistantText(r Row) error {
	return checkTurnNamed(r, func(b AssistantText) bool { return b.MessageID != "" && b.Index >= IndexComplete })
}

func checkReasoning(r Row) error {
	return checkTurnNamed(r, func(b Reasoning) bool { return b.Text != "" })
}

func checkToolCall(r Row) error {
	return checkNamed(r, func(b ToolCall) bool {
		return b.ToolID != "" && (b.Phase == ToolPre || b.Phase == ToolPost || b.Phase == ToolFail)
	})
}

func checkAsk(r Row) error {
	return checkNamed(r, func(b Ask) bool { return b.AskID != "" && b.Event != "" })
}

func checkAskResolved(r Row) error {
	return checkNamed(r, func(b AskResolved) bool {
		return b.AskID != "" && slices.Contains([]string{
			ResolutionAnswered, ResolutionProceeded, ResolutionRefused, ResolutionAbandoned,
		}, b.Resolution)
	})
}

func checkSubagent(r Row) error {
	return checkNamed(r, func(b SubagentBody) bool {
		named := r.Scope != "" || b.SpawnToolID != ""
		phases := []string{SubagentStart, SubagentBound, SubagentResume, SubagentResult, SubagentStop}
		return named && slices.Contains(phases, b.Phase) &&
			(b.Phase != SubagentBound || r.Scope != "" && b.SpawnToolID != "") &&
			(b.Phase != SubagentResume || r.Scope != "")
	})
}

func checkPlan(r Row) error {
	return checkNamed(r, func(b Plan) bool { return b.Op == PlanReplace || b.Op == PlanUpsert })
}

func Check(
	_ State,
	r Row,
) error {
	check, ok := rowChecker(r.Kind)
	if !ok {
		return fmt.Errorf("%w: unknown kind %q", ErrMalformedRow, r.Kind)
	}
	return check(r)
}

func checkTurnNamed[B any](
	r Row,
	named func(B) bool,
) error {
	if r.TurnID == "" {
		return fmt.Errorf("%w: %s without a turn id", ErrMalformedRow, r.Kind)
	}
	return checkNamed(r, named)
}

func checkBody[B any](r Row) error {
	if _, err := DecodeBody[B](r); err != nil {
		return fmt.Errorf("%w: %w", ErrMalformedRow, err)
	}
	return nil
}

func checkSessionBound(r Row) error {
	return checkNamed(r, func(b SessionBound) bool {
		return b.Provider != "" && b.SessionID != "" &&
			(b.Cause == CauseAssigned || b.Cause == CauseAnnounced || b.Cause == CauseFresh || b.Cause == CauseCleared ||
				b.Cause == CauseMoved && b.From != "")
	})
}

func checkNamed[B any](
	r Row,
	named func(B) bool,
) error {
	body, err := DecodeBody[B](r)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrMalformedRow, err)
	}
	if !named(body) {
		return fmt.Errorf("%w: %s body is missing a required field", ErrMalformedRow, r.Kind)
	}
	return nil
}
