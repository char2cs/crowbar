package registry

type Tally struct {
	Covered int
	Total   int
}

func (t Tally) Counted() Tally {
	return Tally{Covered: t.Covered + 1, Total: t.Total + 1}
}

func (t Tally) Missed() Tally {
	return Tally{Covered: t.Covered, Total: t.Total + 1}
}

func (t Tally) Ratio() float64 {
	if t.Total == 0 {
		return 0
	}
	return float64(t.Covered) / float64(t.Total)
}
