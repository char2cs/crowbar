package session

type RefusedSpec struct {
	ExitCode int      `yaml:"exit_code"`
	RPCCode  int      `yaml:"rpc_code"`
	Needles  []string `yaml:"needles"`
}
