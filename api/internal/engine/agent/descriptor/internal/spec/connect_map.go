package spec

type ConnectMap struct {
	URL        string            `yaml:"url"`
	Protocols  string            `yaml:"protocols"`
	Headers    map[string]string `yaml:"headers"`
	Credential string            `yaml:"credential"`
}
