package filescope

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

type FileOutline struct {
	Path      string `json:"path"`
	OldPath   string `json:"oldPath"`
	Hunks     []Hunk `json:"hunks"`
	IsPartial bool   `json:"isPartial"`
}

func (f FileOutline) Named(path string) bool {
	return f.Path == path || f.OldPath == path
}

func (f FileOutline) Ranges(side thread.Side) (
	spans []Span,
) {
	spans = make([]Span, 0, len(f.Hunks))
	for _, hunk := range f.Hunks {
		if found := hunk.on(side); found.count > 0 {
			spans = append(spans, found)
		}
	}
	return spans
}

func (f FileOutline) Holds(
	start int,
	end int,
	side thread.Side,
) bool {
	for _, hunk := range f.Hunks {
		found := hunk.on(side)
		if start >= found.lo && end <= found.lo+found.count-1 {
			return true
		}
	}
	return false
}

func (f FileOutline) HasRanges() bool {
	return len(f.Ranges(thread.SideRight)) > 0 || len(f.Ranges(thread.SideLeft)) > 0
}
