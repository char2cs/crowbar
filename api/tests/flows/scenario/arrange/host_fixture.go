package arrange

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrPairedWithoutTLS = errors.New("scenario: a host paired with the app serves the device listener, so it needs tls")

type HostFixture struct {
	Name  string    `yaml:"name"`
	TLS   bool      `yaml:"tls"`
	Build HostBuild `yaml:"build"`

	Paired bool `yaml:"paired"`
}

func (h HostFixture) Validate() error {
	if err := kind.ValidateName("host name", h.Name); err != nil {
		return err
	}
	if h.Paired && !h.TLS {
		return fmt.Errorf("validate host %q: %w", h.Name, ErrPairedWithoutTLS)
	}
	if h.Build == "" {
		return nil
	}
	return h.Build.Validate()
}
