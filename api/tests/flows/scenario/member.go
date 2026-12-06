package scenario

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

type member struct {
	name     string
	set      bool
	surface  Surface
	validate func() error
}

func validateSingle(
	section string,
	members []member,
	declared []Surface,
) error {
	present := make([]member, 0, len(members))
	for _, candidate := range members {
		if candidate.set {
			present = append(present, candidate)
		}
	}
	if len(present) != 1 {
		return fmt.Errorf("validate %s: %d members set: %w", section, len(present), ErrMemberCount)
	}
	chosen := present[0]
	if chosen.surface != "" && !slices.Contains(declared, chosen.surface) {
		return fmt.Errorf("validate %s %s: surface %q: %w", section, chosen.name, string(chosen.surface), ErrSurfaceNotDeclared)
	}
	if err := chosen.validate(); err != nil {
		return fmt.Errorf("validate %s %s: %w", section, chosen.name, err)
	}
	return nil
}

func requireText(
	field string,
	value string,
) error {
	if value == "" {
		return fmt.Errorf("require %s: %w", field, ErrMissingField)
	}
	return nil
}

func accept() error {
	return nil
}
