package transcript

import (
	"cmp"
	"strings"
	"unicode"
)

const (
	OriginCrowbar  = "crowbar"
	OriginProvider = "provider"
	OriginHarness  = "harness"
	OriginNote     = "note"
)

const (
	DeliveryRestart = "restart"
	DeliveryAPI     = "api"
	DeliveryType    = "type"
)

const (
	ReasonProviderBuiltin = "provider_builtin"
	ReasonNotAcknowledged = "not_acknowledged"
	ReasonRunnerExited    = "runner_exited"
	ReasonDaemonRestart   = "daemon_restart"
	ReasonDeliveryFailed  = "delivery_failed"
	ReasonSessionLost     = "session_lost"
	ReasonRetracted       = "retracted"
	ReasonJoinedTurn      = "joined_turn"
)

const (
	PromptStatusPending   PromptStatus = "pending"
	PromptStatusDelivered PromptStatus = "delivered"
	PromptStatusSettled   PromptStatus = "settled"
)

func Settle(
	st State,
	match func(Prompt) bool,
	reason string,
) (
	[]Row,
	error,
) {
	return settleWith(st, match, PromptSettled{Reason: reason})
}

func SettleConsumed(
	st State,
	match func(Prompt) bool,
	reason string,
) (
	[]Row,
	error,
) {
	return settleWith(st, match, PromptSettled{Consumed: true, Reason: reason})
}

func settleWith(
	st State,
	match func(Prompt) bool,
	outcome PromptSettled,
) (
	rows []Row,
	err error,
) {
	for _, p := range st.PendingPrompts() {
		if !match(p) {
			continue
		}
		outcome.RequestID = p.RequestID
		var r Row
		if r, err = NewRow(KindPromptSettled, "", "", outcome); err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func SettleCarried(
	st State,
	runnerID string,
	reason string,
) (
	[]Row,
	error,
) {
	return Settle(st, func(p Prompt) bool { return p.RunnerID == runnerID }, reason)
}

func SettleUntaken(
	st State,
	match func(Prompt) bool,
	command func(text string) bool,
) (
	[]Row,
	error,
) {
	isCommand := func(p Prompt) bool { return command != nil && command(cmp.Or(p.Dispatch, p.Text)) }
	ran, err := SettleConsumed(st, func(p Prompt) bool { return match(p) && isCommand(p) }, ReasonProviderBuiltin)
	if err != nil {
		return nil, err
	}
	rest, err := Settle(st, func(p Prompt) bool { return match(p) && !isCommand(p) }, ReasonNotAcknowledged)
	return append(ran, rest...), err
}

func SettleOvertaken(
	st State,
	runnerID string,
) (
	[]Row,
	error,
) {
	return Settle(st, func(p Prompt) bool {
		return p.RunnerID == runnerID && p.Delivery == DeliveryType
	}, ReasonNotAcknowledged)
}

func SettleOrphaned(
	st State,
	live func(runnerID string) bool,
) (
	[]Row,
	error,
) {
	return Settle(st, func(p Prompt) bool { return p.RunnerID != "" && !live(p.RunnerID) }, ReasonRunnerExited)
}

func (p Prompt) Runs(command string) bool {
	rest, found := strings.CutPrefix(strings.TrimSpace(cmp.Or(p.Dispatch, p.Text)), command)
	return found && command != "" && (rest == "" || rest != strings.TrimLeftFunc(rest, unicode.IsSpace))
}
