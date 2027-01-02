package wire

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	FrameReady  = "ready"
	FrameEntity = "entity"
	FrameSynced = "synced"
	FrameClosed = "closed"
	FrameSignal = "signal"
	FrameError  = "error"
	FrameRow    = "row"
	FrameDelta  = "delta"
)

const (
	SignalFileChange     = "file_change"
	SignalDiagnostics    = "diagnostics"
	SignalExtensionEvent = "extension.event"
)

const (
	ReasonResync  = "resync"
	ReasonRefused = "refused"
	ReasonDeleted = "deleted"
)

const QueueSize = 1024

const HardQueueSize = 64 * QueueSize

const (
	MaxScopeLen = 256
	MaxScopes   = 256
)

const CloseResync = 4000

type Frame struct {
	T       string           `json:"t"`
	Scope   string           `json:"scope,omitempty"`
	Epoch   string           `json:"epoch,omitempty"`
	Kind    string           `json:"kind,omitempty"`
	ID      string           `json:"id,omitempty"`
	V       uint64           `json:"v,omitempty"`
	Data    json.RawMessage  `json:"data,omitempty"`
	Gone    bool             `json:"gone,omitempty"`
	Seq     int64            `json:"seq,omitempty"`
	From    int64            `json:"from,omitempty"`
	Earlier *work.Earlier    `json:"earlier,omitempty"`
	Row     *row.Row         `json:"row,omitempty"`
	Delta   *ledger.Delta    `json:"delta,omitempty"`
	Reason  string           `json:"reason,omitempty"`
	Problem *problem.Problem `json:"problem,omitempty"`
	Unread  []string         `json:"unread,omitempty"`
}

func Ready(
	epoch string,
) Frame {
	return Frame{T: FrameReady, Epoch: epoch}
}

func Synced(
	scope string,
	unread ...string,
) Frame {
	return Frame{T: FrameSynced, Scope: scope, Unread: unread}
}

func Closed(
	scope string,
	reason string,
	p *problem.Problem,
) Frame {
	return Frame{T: FrameClosed, Scope: scope, Reason: reason, Problem: p}
}

func Errored(
	p problem.Problem,
) Frame {
	return Frame{T: FrameError, Problem: &p}
}
