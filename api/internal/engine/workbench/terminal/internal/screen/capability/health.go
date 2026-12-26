package capability

type Health interface {
	Degraded() bool

	ParsePanics() int
}
