package prompt

import (
	"cmp"
	"strings"
	"time"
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
	ReasonNotStarted      = "not_started"
)

type Prompt struct {
	RequestID, TurnID, Text, Dispatch, Delivery, RunnerID string
	Status                                                Status
	Consumed                                              bool
	Reason                                                string
	At                                                    time.Time
}

func (p Prompt) LostItsSession() bool {
	return p.Status == StatusSettled && !p.Consumed && p.Reason == ReasonSessionLost
}

func (p Prompt) Runs(command string) bool {
	rest, found := strings.CutPrefix(strings.TrimSpace(cmp.Or(p.Dispatch, p.Text)), command)
	return found && command != "" && (rest == "" || rest != strings.TrimLeftFunc(rest, unicode.IsSpace))
}
