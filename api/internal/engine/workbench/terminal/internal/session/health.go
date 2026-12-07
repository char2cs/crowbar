package session

type Health interface {
	Degraded() bool

	ParsePanics() int
}
