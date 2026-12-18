package trait

type Health interface {
	Degraded() bool

	ParsePanics() int
}
