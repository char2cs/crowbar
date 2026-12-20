package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

type Frame struct {
	Type  Type               `json:"type"`
	Row   *ledger.Row        `json:"row,omitempty"`
	Seq   int64              `json:"seq,omitempty"`
	From  int64              `json:"from,omitempty"`
	Delta *session.FeedDelta `json:"delta,omitempty"`
	Live  *state.Thread      `json:"live,omitempty"`
}
