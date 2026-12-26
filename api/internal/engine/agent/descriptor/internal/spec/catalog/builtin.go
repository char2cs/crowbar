package catalog

type Builtin struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Terminal    bool   `yaml:"terminal"`
}
