package spec

type ModelSpec struct {
	Available []string           `yaml:"available"`
	Discover  *ModelDiscoverSpec `yaml:"discover"`
	Manifest  *ModelManifestSpec `yaml:"manifest"`
	Strategy  string             `yaml:"strategy"`
	Apply     InjectSteps        `yaml:"apply"`
	APIApply  InjectSteps        `yaml:"api_apply"`
	IDSplit   *ModelIDSplit      `yaml:"id_split"`
}
