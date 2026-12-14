package extkit

type coverageManifest struct {
	Provides []string   `yaml:"provides"`
	Uses     []struct{} `yaml:"uses"`
	Events   struct {
		Subscribe []string `yaml:"subscribe"`
		Emit      []string `yaml:"emit"`
	} `yaml:"events"`
	Contributes struct {
		Folders struct {
			Owner bool `yaml:"owner"`
		} `yaml:"folders"`
		Decorations     []string         `yaml:"decorations"`
		Constraints     []string         `yaml:"constraints"`
		Slots           []string         `yaml:"slots"`
		Actions         []map[string]any `yaml:"actions"`
		Views           []map[string]any `yaml:"views"`
		Commands        []map[string]any `yaml:"commands"`
		Modals          []struct{}       `yaml:"modals"`
		IDETabs         []struct{}       `yaml:"ide-tabs"`
		Sidebars        []struct{}       `yaml:"sidebars"`
		AttachmentTypes []struct{}       `yaml:"attachment-types"`
		BlockRenderers  []struct{}       `yaml:"block-renderers"`
		Settings        []struct{}       `yaml:"settings"`
		Tools           []struct{}       `yaml:"tools"`
	} `yaml:"contributes"`
}
