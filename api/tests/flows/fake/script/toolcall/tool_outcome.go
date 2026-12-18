package toolcall

type ToolOutcome struct {
	Status       string `yaml:"status"`
	Result       string `yaml:"result"`
	Error        string `yaml:"error"`
	Output       string `yaml:"output"`
	OutputStream string `yaml:"output_stream"`
	OutputLines  int    `yaml:"output_lines"`
	ExitCode     *int   `yaml:"exit_code"`
	MS           int    `yaml:"ms"`
}
