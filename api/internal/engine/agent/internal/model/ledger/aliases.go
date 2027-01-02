package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
)

var (
	ErrMoveWaits     = move.ErrWaits
	ErrUnreadableRow = ledgerrow.ErrUnreadable
)

type Kind = ledgerrow.Kind

const (
	KindAsk           = ledgerrow.KindAsk
	KindAskResolved   = ledgerrow.KindAskResolved
	KindMarker        = ledgerrow.KindMarker
	KindMove          = ledgerrow.KindMove
	KindRunnerExited  = ledgerrow.KindRunnerExited
	KindRunnerStarted = ledgerrow.KindRunnerStarted
	KindSessionBound  = ledgerrow.KindSessionBound
	KindShell         = ledgerrow.KindShell
	KindToolCall      = ledgerrow.KindToolCall
	KindTurnEnded     = ledgerrow.KindTurnEnded
	KindTurnFailed    = ledgerrow.KindTurnFailed
	KindTurnStarted   = ledgerrow.KindTurnStarted
	KindUserMessage   = ledgerrow.KindUserMessage
)

type (
	Row     = ledgerrow.Row
	State   = ledger.State
	Summary = ledger.Summary
)

type Turn = chat.LedgerTurn

type WindowSpec = ledgerrow.WindowSpec

type PreviewCaps = ledgerrow.PreviewCaps

const (
	DetailPreview  = ledgerrow.DetailPreview
	MessagePreview = ledgerrow.MessagePreview
)

type Trail = conversation.Trail

type EarlierWork = work.Earlier

type Run = work.Run
