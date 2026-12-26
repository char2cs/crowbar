package daemon

type Readiness int

const (
	ReadyLine Readiness = iota
	ReadyHealth
)
