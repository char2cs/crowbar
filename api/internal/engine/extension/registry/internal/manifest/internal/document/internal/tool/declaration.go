package tool

type Declaration struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Schema      string `yaml:"schema"`
	ReadOnly    bool   `yaml:"read-only"`
}
