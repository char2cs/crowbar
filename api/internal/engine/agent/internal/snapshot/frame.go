package snapshot

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

type Frame struct {
	Type  FrameType         `json:"type"`
	Row   *ledger.Row       `json:"row,omitempty"`
	Seq   int64             `json:"seq,omitempty"`
	From  int64             `json:"from,omitempty"`
	Delta *ledger.FeedDelta `json:"delta,omitempty"`
}
