package document

type IDETab struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Icon  string `yaml:"icon"`
	Entry string `yaml:"entry"`
	When  string `yaml:"when"`
}

type View struct {
	ID    string `yaml:"id"`
	Entry string `yaml:"entry"`
	For   string `yaml:"for"`
}

type Sidebar struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Icon  string `yaml:"icon"`
	Entry string `yaml:"entry"`
}

type Modal struct {
	ID     string   `yaml:"id"`
	Title  string   `yaml:"title"`
	Entry  string   `yaml:"entry"`
	Size   string   `yaml:"size"`
	Params []string `yaml:"params"`
}

type AttachmentType struct {
	ID    string   `yaml:"id"`
	Title string   `yaml:"title"`
	Icon  string   `yaml:"icon"`
	Mime  []string `yaml:"mime"`
	Open  string   `yaml:"open"`
}

type BlockRenderer struct {
	Lang  string `yaml:"lang"`
	Entry string `yaml:"entry"`
}
