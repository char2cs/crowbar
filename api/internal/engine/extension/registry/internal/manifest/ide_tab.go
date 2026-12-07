package manifest

type IDETab struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Icon  string `yaml:"icon"`
	Entry string `yaml:"entry"`
	When  string `yaml:"when"`
}
