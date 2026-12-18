package probeexec

type ProbeEndpoint struct {
	Argv []string
	Env  []string
	Run  ProbeConnect
}
