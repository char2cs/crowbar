package engine

type Readiness int

const (
	ReadyLine Readiness = iota
	ReadyHealth
)
