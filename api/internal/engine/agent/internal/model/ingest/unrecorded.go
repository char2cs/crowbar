package ingest

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
)

type Unrecorded struct {
	Answers   []delta.RowDraftText
	Reasoning []delta.RowDraftText
	Diff      []delta.RowDraftText
}
