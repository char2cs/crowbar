package migrate

type Handoff interface {
	Handoff() (
		entries []Entry,
		err error,
	)
}
