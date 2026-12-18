package document

type Contributes struct {
	Folders         FolderContribution `yaml:"folders"`
	Decorations     []string           `yaml:"decorations"`
	Actions         []Action           `yaml:"actions"`
	Handlers        []string           `yaml:"handlers"`
	Slots           []string           `yaml:"slots"`
	Constraints     []string           `yaml:"constraints"`
	IDETabs         []IDETab           `yaml:"ide-tabs"`
	Views           []View             `yaml:"views"`
	Sidebars        []Sidebar          `yaml:"sidebars"`
	Modals          []Modal            `yaml:"modals"`
	Commands        []Command          `yaml:"commands"`
	AttachmentTypes []AttachmentType   `yaml:"attachment-types"`
	BlockRenderers  []BlockRenderer    `yaml:"block-renderers"`
	Settings        []Setting          `yaml:"settings"`
	SettingsPage    string             `yaml:"settings-page"`
	Tools           []Tool             `yaml:"tools"`
}

type FolderContribution struct {
	Owner       bool         `yaml:"owner"`
	Rename      string       `yaml:"rename"`
	Icon        string       `yaml:"icon"`
	IconSources []IconSource `yaml:"icon-sources"`
	Remove      string       `yaml:"remove"`
}

type IconSource struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	Icon  string `yaml:"icon"`
}

type Tool struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Schema      string `yaml:"schema"`
	ReadOnly    bool   `yaml:"read-only"`
}

type Setting struct {
	Key         string `yaml:"key"`
	Section     string `yaml:"section"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Type        string `yaml:"type"`
	Default     any    `yaml:"default"`
	Scope       string `yaml:"scope"`
}
