package session

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

type (
	Ask          = ask.Ask
	AskResolved  = ask.Resolved
	Conversation = conversation.Conversation
)

const (
	ConversationBound = conversation.Bound
	ConversationLost  = conversation.Lost
)

type (
	FeedDelta = ledger.Delta
	Marker    = marker.Marker
)

const (
	MarkerCompactionStarted = marker.CompactionStarted
	MarkerEffortChanged     = marker.EffortChanged
	MarkerFromRecord        = marker.FromRecord
	MarkerModelChanged      = marker.ModelChanged
	MarkerProviderSwitched  = marker.ProviderSwitched
	MarkerSessionChanged    = marker.SessionChanged
	MarkerSessionConflict   = marker.SessionConflict
	MarkerStopped           = marker.Stopped
	MarkerWarning           = marker.Warning
)

type (
	Bound     = ledgersession.Bound
	ShellBody = shell.Body
)

const ShellStopping = shell.Stopping

type ToolCall = tool.Call

const ToolPost = tool.Post

type (
	TurnFailed  = turn.Failed
	TurnStarted = turn.Started
)
