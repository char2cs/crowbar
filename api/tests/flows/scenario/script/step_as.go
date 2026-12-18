package script

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

var (
	ErrUnknownAs  = errors.New("scenario: unknown step identity")
	ErrAsNeedsAPI = errors.New("scenario: as applies to post and get steps only")
)

type StepAs string

const AsRunner StepAs = "runner"

func stepIdentities() []StepAs {
	return []StepAs{AsRunner}
}

func (a StepAs) Validate() error {
	if slices.Contains(stepIdentities(), a) {
		return nil
	}
	return fmt.Errorf("validate step identity: %q, allowed %s: %w", string(a), condition.JoinNames(stepIdentities()), ErrUnknownAs)
}

func (s Step) validateAs() error {
	if s.As == "" {
		return nil
	}
	if err := s.As.Validate(); err != nil {
		return err
	}
	if s.Post == nil && s.Get == nil {
		return fmt.Errorf("validate step identity %q: %w", string(s.As), ErrAsNeedsAPI)
	}
	return nil
}
