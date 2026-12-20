package session

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type (
	Ask          = ledger.Ask
	AskResolved  = ledger.AskResolved
	Conversation = ledger.Conversation
)

const (
	ConversationBound = ledger.ConversationBound
	ConversationLost  = ledger.ConversationLost
)

type (
	FeedDelta = ledger.FeedDelta
	Marker    = ledger.Marker
)

const (
	MarkerCompactionStarted = ledger.MarkerCompactionStarted
	MarkerEffortChanged     = ledger.MarkerEffortChanged
	MarkerFromRecord        = ledger.MarkerFromRecord
	MarkerModelChanged      = ledger.MarkerModelChanged
	MarkerProviderSwitched  = ledger.MarkerProviderSwitched
	MarkerSessionChanged    = ledger.MarkerSessionChanged
	MarkerSessionConflict   = ledger.MarkerSessionConflict
	MarkerStopped           = ledger.MarkerStopped
	MarkerWarning           = ledger.MarkerWarning
)

type (
	SessionBound = ledger.SessionBound
	ShellBody    = ledger.ShellBody
)

const ShellStopping = ledger.ShellStopping

type ToolCall = ledger.ToolCall

const ToolPost = ledger.ToolPost

type (
	TurnFailed  = ledger.TurnFailed
	TurnStarted = ledger.TurnStarted
)
