package fake

type Composer struct {
	Ghost    string            `yaml:"ghost"`
	Suggests map[string]string `yaml:"suggests"`
}
