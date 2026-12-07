package manifest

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
