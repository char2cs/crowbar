package model

type Health interface {
	Degraded() bool

	ParsePanics() int
}
