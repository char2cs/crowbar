package tool

type Hunk struct {
	OldStart int `json:"oldStart"`
	OldLines int `json:"oldLines"`
	NewStart int `json:"newStart"`
	NewLines int `json:"newLines"`
}

func (h Hunk) on(side Side) span {
	if side == SideLeft {
		return span{lo: h.OldStart, count: h.OldLines}
	}
	return span{lo: h.NewStart, count: h.NewLines}
}
