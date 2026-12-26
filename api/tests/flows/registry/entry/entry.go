package entry

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var (
	ErrAreaMismatch         = errors.New("registry: area does not match the id")
	ErrRetiredWithoutReason = errors.New("registry: retired flow has no retired reason")
	ErrReasonOnLiveFlow     = errors.New("registry: live flow carries a retired reason")
)

type Entry struct {
	ID          kind.ID     `yaml:"id"`
	Area        string      `yaml:"area"`
	Destination Destination `yaml:"destination"`
	Retired     string      `yaml:"retired"`
}

func (e Entry) Validate() error {
	if err := e.ID.Validate(); err != nil {
		return err
	}
	if e.Area != e.ID.Area() {
		return fmt.Errorf("validate entry %s: area %q: %w", e.ID, e.Area, ErrAreaMismatch)
	}
	if err := e.Destination.Validate(); err != nil {
		return fmt.Errorf("validate entry %s: %w", e.ID, err)
	}
	retired := e.Destination.IsRetired()
	if retired && e.Retired == "" {
		return fmt.Errorf("validate entry %s: %w", e.ID, ErrRetiredWithoutReason)
	}
	if !retired && e.Retired != "" {
		return fmt.Errorf("validate entry %s: %w", e.ID, ErrReasonOnLiveFlow)
	}
	return nil
}
