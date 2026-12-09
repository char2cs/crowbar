package spawn

type ProbeEndpoint struct {
	Argv []string
	Env  []string
	Run  ProbeConnect
}
