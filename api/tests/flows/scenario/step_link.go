package scenario

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

const (
	defaultStepPrefix = "step-"
	listSeparator     = ", "
)

var (
	ErrDuplicateStepID = errors.New("scenario: step id used twice")
	ErrUnknownHost     = errors.New("scenario: step targets a host that given does not declare")
	ErrUnknownStep     = errors.New("scenario: engine-kill9 variant names no step of this scenario")
)

func (s Scenario) withStepIDs() Scenario {
	steps := make([]script.Step, len(s.When))
	copy(steps, s.When)
	for index := range steps {
		if steps[index].ID == "" {
			steps[index].ID = defaultStepPrefix + strconv.Itoa(index+1)
		}
	}
	s.When = steps
	return s
}

func (s Scenario) stepIDs() (ids []string) {
	for _, step := range s.When {
		ids = append(ids, step.ID)
	}
	return ids
}

func (s Scenario) validateStepLinks() error {
	seen := map[string]struct{}{}
	hosts := s.hostNames()
	for _, step := range s.When {
		if _, twice := seen[step.ID]; twice && step.ID != "" {
			return fmt.Errorf("validate step %q: %w", step.ID, ErrDuplicateStepID)
		}
		seen[step.ID] = struct{}{}
		if _, declared := hosts[step.Host]; step.Host != "" && !declared {
			return fmt.Errorf("validate step %q: host %q: %w", step.ID, step.Host, ErrUnknownHost)
		}
	}
	for _, check := range s.Then {
		if _, declared := hosts[check.Host]; check.Host != "" && !declared {
			return fmt.Errorf("validate check: host %q: %w", check.Host, ErrUnknownHost)
		}
	}
	return nil
}

func (s Scenario) validateRestartSteps() error {
	ids := s.stepIDs()
	for _, variant := range s.Variants {
		step, atStep := variant.Kill9Step()
		if !atStep {
			step, atStep = variant.ShutdownStep()
		}
		if atStep && !slices.Contains(ids, step) {
			return fmt.Errorf("validate variant %q: steps are %s: %w", string(variant), strings.Join(ids, listSeparator), ErrUnknownStep)
		}
	}
	return nil
}
