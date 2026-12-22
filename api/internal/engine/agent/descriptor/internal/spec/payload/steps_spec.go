package payload

type StepsSpec struct {
	Items     string            `yaml:"items"`
	Text      string            `yaml:"text"`
	Status    string            `yaml:"status"`
	StatusMap map[string]string `yaml:"status_map"`
}
