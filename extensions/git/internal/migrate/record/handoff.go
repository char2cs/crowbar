package record

type Handoff interface {
	Handoff() (
		entries []Entry,
		err error,
	)
}
