package prompt

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	Person                                                bool
	Interrupted                                           bool
	TakeBack                                              string
}

func (p Prompt) Mentions(threadID string) bool {
	unread := p.Status == StatusSettled && !p.Consumed
	if !p.Person || unread {
		return false
	}
	return slices.Contains(thread.Mentioned(p.Text), threadID)
}

func (p Prompt) Failed() bool {
	if p.Status != StatusSettled || p.Consumed {
		return false
	}
	switch p.Reason {
	case ReasonNotAcknowledged, ReasonRunnerExited, ReasonDaemonRestart, ReasonDeliveryFailed, ReasonSessionLost, ReasonNotStarted:
		return true
	}
	return false
}

func (p Prompt) Runs(command string) bool {
	rest, found := strings.CutPrefix(strings.TrimSpace(cmp.Or(p.Dispatch, p.Text)), command)
	return found && command != "" && (rest == "" || rest != strings.TrimLeftFunc(rest, unicode.IsSpace))
}
