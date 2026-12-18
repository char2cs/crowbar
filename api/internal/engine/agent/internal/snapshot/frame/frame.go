package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Frame struct {
	Type  Type                             `json:"type"`
	Row   *transcript.AliasLedgerRow       `json:"row,omitempty"`
	Seq   int64                            `json:"seq,omitempty"`
	From  int64                            `json:"from,omitempty"`
	Delta *transcript.AliasLedgerFeedDelta `json:"delta,omitempty"`
	Live  *state.Thread                    `json:"live,omitempty"`
}
