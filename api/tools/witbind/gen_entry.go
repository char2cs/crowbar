package witbind

type genEntry struct {
	Type  *WitType
	Key   string
	Go    string
	Lift  bool
	Lower bool
}

func (e *genEntry) has(dir genDirection) bool {
	if dir == genLift {
		return e.Lift
	}
	return e.Lower
}

func (e *genEntry) mark(dir genDirection) {
	if dir == genLift {
		e.Lift = true
		return
	}
	e.Lower = true
}
