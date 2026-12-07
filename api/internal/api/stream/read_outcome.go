package stream

type readOutcome struct {
	snap ReadSnapshot
	err  error
}
