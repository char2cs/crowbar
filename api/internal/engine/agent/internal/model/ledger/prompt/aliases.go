package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	DeliveryAPI     = ledger.DeliveryAPI
	DeliveryRestart = ledger.DeliveryRestart
	DeliveryType    = ledger.DeliveryType
	OriginCrowbar   = ledger.OriginCrowbar
)

type (
	Prompt       = ledger.Prompt
	PromptStatus = ledger.PromptStatus
)

const (
	PromptStatusDelivered = ledger.PromptStatusDelivered
	PromptStatusPending   = ledger.PromptStatusPending
	PromptStatusSettled   = ledger.PromptStatusSettled
	ReasonDaemonRestart   = ledger.ReasonDaemonRestart
	ReasonDeliveryFailed  = ledger.ReasonDeliveryFailed
	ReasonProviderBuiltin = ledger.ReasonProviderBuiltin
	ReasonRetracted       = ledger.ReasonRetracted
	ReasonRunnerExited    = ledger.ReasonRunnerExited
	ReasonSessionLost     = ledger.ReasonSessionLost
	ReasonStopped         = ledger.ReasonStopped
	ResolutionAnswered    = ledger.ResolutionAnswered
	ResolutionProceeded   = ledger.ResolutionProceeded
	TurnStatusDone        = ledger.TurnStatusDone
	TurnStatusInterrupted = ledger.TurnStatusInterrupted
)

type UserMessage = ledger.UserMessage
