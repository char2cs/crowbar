package filescope

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

type Hunk struct {
	OldStart int `json:"oldStart"`
	OldLines int `json:"oldLines"`
	NewStart int `json:"newStart"`
	NewLines int `json:"newLines"`
}

func (h Hunk) on(side thread.Side) Span {
	if side == thread.SideLeft {
		return Span{lo: h.OldStart, count: h.OldLines}
	}
	return Span{lo: h.NewStart, count: h.NewLines}
}
