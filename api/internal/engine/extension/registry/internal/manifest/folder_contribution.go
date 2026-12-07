package manifest

type FolderContribution struct {
	Owner       bool         `yaml:"owner"`
	Rename      string       `yaml:"rename"`
	Icon        string       `yaml:"icon"`
	IconSources []IconSource `yaml:"icon-sources"`
	Remove      string       `yaml:"remove"`
}
