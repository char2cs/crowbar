package kind

import (
	"errors"
	"fmt"
	"slices"
)

var (
	ErrMemberCount        = errors.New("scenario: exactly one member required")
	ErrSurfaceNotDeclared = errors.New("scenario: surface not declared in header")
	ErrMissingField       = errors.New("scenario: missing field")
)

type Member struct {
	Name     string
	Set      bool
	Surface  Surface
	Validate func() error
}

func ValidateSingle(
	section string,
	members []Member,
	declared []Surface,
) error {
	present := make([]Member, 0, len(members))
	for _, candidate := range members {
		if candidate.Set {
			present = append(present, candidate)
		}
	}
	if len(present) != 1 {
		return fmt.Errorf("validate %s: %d members set: %w", section, len(present), ErrMemberCount)
	}
	chosen := present[0]
	if chosen.Surface != "" && !slices.Contains(declared, chosen.Surface) {
		return fmt.Errorf("validate %s %s: surface %q: %w", section, chosen.Name, string(chosen.Surface), ErrSurfaceNotDeclared)
	}
	if err := chosen.Validate(); err != nil {
		return fmt.Errorf("validate %s %s: %w", section, chosen.Name, err)
	}
	return nil
}

func RequireText(
	field string,
	value string,
) error {
	if value == "" {
		return fmt.Errorf("require %s: %w", field, ErrMissingField)
	}
	return nil
}

func Accept() error {
	return nil
}
