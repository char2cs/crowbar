package manifest

type Modal struct {
	ID     string   `yaml:"id"`
	Title  string   `yaml:"title"`
	Entry  string   `yaml:"entry"`
	Size   string   `yaml:"size"`
	Params []string `yaml:"params"`
}
