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
)

type (
	Prompt = ledgerprompt.Prompt
	Status = ledgerprompt.Status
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
	ReasonExtensionOff    = turn.ReasonExtensionOff
	ReasonNotAcknowledged = ledgerprompt.ReasonNotAcknowledged
	ResolutionAnswered    = ask.ResolutionAnswered
	ResolutionProceeded   = ask.ResolutionProceeded
	TurnStatusDone        = turn.StatusDone
	TurnStatusInterrupted = turn.StatusInterrupted
)

type (
	UserMessage = ledgerprompt.UserMessage
	Settled     = ledgerprompt.Settled
)
