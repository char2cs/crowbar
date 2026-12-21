package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

var (
	ErrMoveWaits     = ledger.ErrMoveWaits
	ErrUnreadableRow = ledger.ErrUnreadableRow
)

type Kind = ledger.Kind

const (
	KindAsk           = ledger.KindAsk
	KindAskResolved   = ledger.KindAskResolved
	KindMarker        = ledger.KindMarker
	KindMove          = ledger.KindMove
	KindRunnerExited  = ledger.KindRunnerExited
	KindRunnerStarted = ledger.KindRunnerStarted
	KindSessionBound  = ledger.KindSessionBound
	KindShell         = ledger.KindShell
	KindToolCall      = ledger.KindToolCall
	KindTurnEnded     = ledger.KindTurnEnded
	KindTurnFailed    = ledger.KindTurnFailed
	KindTurnStarted   = ledger.KindTurnStarted
	KindUserMessage   = ledger.KindUserMessage
)

type (
	Row   = ledger.Row
	State = ledger.State
)

type Turn = chat.LedgerTurn

type WindowSpec = ledger.WindowSpec
