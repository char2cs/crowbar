package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

type Frame struct {
	Type    Type                `json:"type"`
	Row     *ledger.Row         `json:"row,omitempty"`
	Seq     int64               `json:"seq,omitempty"`
	From    int64               `json:"from,omitempty"`
	Earlier *ledger.EarlierWork `json:"earlier,omitempty"`
	Delta   *session.FeedDelta  `json:"delta,omitempty"`
	Live    *snapshot.Thread    `json:"live,omitempty"`
}
