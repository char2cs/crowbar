package spec

type RequestSpec struct {
	Method   string            `yaml:"method"`
	Path     string            `yaml:"path"`
	Body     map[string]any    `yaml:"body"`
	Capture  map[string]string `yaml:"capture"`
	OKStatus []int             `yaml:"ok_status"`
}
