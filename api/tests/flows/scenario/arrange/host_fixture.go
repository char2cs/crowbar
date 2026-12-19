package arrange

import "github.com/char2cs/crowbar/api/tests/flows/scenario/kind"

type HostFixture struct {
	Name  string    `yaml:"name"`
	TLS   bool      `yaml:"tls"`
	Build HostBuild `yaml:"build"`
}

func (h HostFixture) Validate() error {
	if err := kind.ValidateName("host name", h.Name); err != nil {
		return err
	}
	if h.Build == "" {
		return nil
	}
	return h.Build.Validate()
}
