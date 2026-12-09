package tool

type Hunk struct {
	OldStart int
	OldLines int
	NewStart int
	NewLines int
}

func (h Hunk) on(side Side) span {
	if side == SideLeft {
		return span{lo: h.OldStart, count: h.OldLines}
	}
	return span{lo: h.NewStart, count: h.NewLines}
}
