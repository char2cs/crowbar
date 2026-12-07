package spec

type SessionRefusedSpec struct {
	ExitCode int      `yaml:"exit_code"`
	RPCCode  int      `yaml:"rpc_code"`
	Needles  []string `yaml:"needles"`
}
