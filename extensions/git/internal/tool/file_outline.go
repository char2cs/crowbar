package tool

type FileOutline struct {
	Path      string `json:"path"`
	OldPath   string `json:"oldPath"`
	Hunks     []Hunk `json:"hunks"`
	IsPartial bool   `json:"isPartial"`
}

func (f FileOutline) named(path string) bool {
	return f.Path == path || f.OldPath == path
}

func (f FileOutline) ranges(side Side) (
	spans []span,
) {
	spans = make([]span, 0, len(f.Hunks))
	for _, hunk := range f.Hunks {
		if found := hunk.on(side); found.count > 0 {
			spans = append(spans, found)
		}
	}
	return spans
}

func (f FileOutline) holds(
	start int,
	end int,
	side Side,
) bool {
	for _, hunk := range f.Hunks {
		found := hunk.on(side)
		if start >= found.lo && end <= found.lo+found.count-1 {
			return true
		}
	}
	return false
}

func (f FileOutline) hasRanges() bool {
	return len(f.ranges(SideRight)) > 0 || len(f.ranges(SideLeft)) > 0
}
