package extkit

type rerunManifest struct {
	ID          string `yaml:"id"`
	Version     string `yaml:"version"`
	Contributes struct {
		Actions []struct {
			ID string `yaml:"id"`
		} `yaml:"actions"`
	} `yaml:"contributes"`
	Events struct {
		Subscribe []string `yaml:"subscribe"`
	} `yaml:"events"`
}
