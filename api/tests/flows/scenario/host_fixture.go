package scenario

type HostFixture struct {
	Name  string    `yaml:"name"`
	TLS   bool      `yaml:"tls"`
	Build HostBuild `yaml:"build"`
}

func (h HostFixture) Validate() error {
	if err := validateName("host name", h.Name); err != nil {
		return err
	}
	if h.Build == "" {
		return nil
	}
	return h.Build.Validate()
}
