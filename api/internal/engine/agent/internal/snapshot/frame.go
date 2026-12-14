package snapshot

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type Frame struct {
	Type  FrameType                        `json:"type"`
	Row   *transcript.AliasLedgerRow       `json:"row,omitempty"`
	Seq   int64                            `json:"seq,omitempty"`
	From  int64                            `json:"from,omitempty"`
	Delta *transcript.AliasLedgerFeedDelta `json:"delta,omitempty"`
	Live  *Thread                          `json:"live,omitempty"`
}
