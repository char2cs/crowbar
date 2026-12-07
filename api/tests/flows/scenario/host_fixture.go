package scenario

type HostFixture struct {
	Name string `yaml:"name"`
	TLS  bool   `yaml:"tls"`
}

func (h HostFixture) Validate() error {
	return validateName("host name", h.Name)
}
