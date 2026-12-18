package row

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
)

type Unrecorded struct {
	Answers   []delta.RowDraftText
	Reasoning []delta.RowDraftText
	Diff      []delta.RowDraftText
}
