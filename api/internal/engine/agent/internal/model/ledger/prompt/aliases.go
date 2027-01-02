package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

const (
	DeliveryAPI     = ledgerprompt.DeliveryAPI
	DeliveryRestart = ledgerprompt.DeliveryRestart
	DeliveryType    = ledgerprompt.DeliveryType
	OriginCrowbar   = ledgerprompt.OriginCrowbar
	FateRetracted   = ledgerprompt.FateRetracted
	FateUnknown     = ledgerprompt.FateUnknown
)

type (
	Outcome = ledgerprompt.Outcome
	Prompt  = ledgerprompt.Prompt
	Status  = ledgerprompt.Status
)

const (
	StatusDelivered       = ledgerprompt.StatusDelivered
	StatusPending         = ledgerprompt.StatusPending
	StatusSettled         = ledgerprompt.StatusSettled
	ReasonDaemonRestart   = ledgerprompt.ReasonDaemonRestart
	ReasonDeliveryFailed  = ledgerprompt.ReasonDeliveryFailed
	ReasonNotStarted      = ledgerprompt.ReasonNotStarted
	ReasonProviderBuiltin = ledgerprompt.ReasonProviderBuiltin
	ReasonRetracted       = ledgerprompt.ReasonRetracted
	ReasonRunnerExited    = ledgerprompt.ReasonRunnerExited
	ReasonSessionLost     = ledgerprompt.ReasonSessionLost
	ReasonStopped         = turn.ReasonStopped
	ResolutionAnswered    = ask.ResolutionAnswered
	ResolutionProceeded   = ask.ResolutionProceeded
	TurnStatusDone        = turn.StatusDone
	TurnStatusInterrupted = turn.StatusInterrupted
)

type UserMessage = ledgerprompt.UserMessage
