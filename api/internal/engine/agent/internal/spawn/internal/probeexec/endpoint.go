package probeexec

type Endpoint struct {
	Argv []string
	Env  []string
	Run  ProbeConnect
}
