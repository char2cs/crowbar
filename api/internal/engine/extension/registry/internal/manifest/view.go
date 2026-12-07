package manifest

type View struct {
	ID    string `yaml:"id"`
	Entry string `yaml:"entry"`
	For   string `yaml:"for"`
}
