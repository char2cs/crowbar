package permission

type ProcessTemplate struct {
	Program     string   `yaml:"program"`
	DenyArgs    []string `yaml:"deny-args"`
	AllowConfig []string `yaml:"allow-config"`
	Env         []string `yaml:"env"`
}
