package script

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var (
	ErrUnknownAPIVersion = errors.New("scenario: versions names an API version the suite does not run")
	ErrEmptyVersion      = errors.New("scenario: a version override must replace expect, capture or wait-for")
	ErrVersionTarget     = errors.New("scenario: a version override replaces a field the step does not have")
)

type StepVersion struct {
	Expect  map[string]any    `yaml:"expect"`
	Capture map[string]string `yaml:"capture"`
	WaitFor *invoke.WaitFor   `yaml:"wait-for"`
}

func apiVersions() []daemon.APIVersion {
	return []daemon.APIVersion{daemon.V0, daemon.V1}
}

func (v StepVersion) empty() bool {
	return len(v.Expect) == 0 && len(v.Capture) == 0 && v.WaitFor == nil
}

func (s Step) hasCall() bool {
	return s.Post != nil || s.Get != nil || s.GetUntil != nil
}

func (s Step) validateVersions(
	declared []kind.Surface,
) error {
	for _, version := range slices.Sorted(maps.Keys(s.Versions)) {
		if err := s.validateVersion(version, declared); err != nil {
			return err
		}
	}
	return nil
}

func (s Step) validateVersion(
	version daemon.APIVersion,
	declared []kind.Surface,
) error {
	override := s.Versions[version]
	if !slices.Contains(apiVersions(), version) {
		return fmt.Errorf("validate step versions %q: %w", string(version), ErrUnknownAPIVersion)
	}
	if override.empty() {
		return fmt.Errorf("validate step versions %q: %w", string(version), ErrEmptyVersion)
	}
	missingCall := len(override.Expect) > 0 && !s.hasCall()
	missingWait := override.WaitFor != nil && s.WaitFor == nil
	if missingCall || missingWait {
		return fmt.Errorf("validate step versions %q: %w", string(version), ErrVersionTarget)
	}
	return s.ForVersion(version).Validate(declared)
}

func (s Step) ForVersion(
	version daemon.APIVersion,
) Step {
	override, found := s.Versions[version]
	s.Versions = nil
	if !found {
		return s
	}
	if len(override.Expect) > 0 {
		s.Post = withExpect(s.Post, override.Expect)
		s.Get = withExpect(s.Get, override.Expect)
		s.GetUntil = untilWithExpect(s.GetUntil, override.Expect)
	}
	if len(override.Capture) > 0 {
		s.Capture = override.Capture
	}
	if override.WaitFor != nil {
		s.WaitFor = override.WaitFor
	}
	return s
}

func withExpect(
	call *invoke.Call,
	expect map[string]any,
) *invoke.Call {
	if call == nil {
		return nil
	}
	replaced := *call
	replaced.Expect = expect
	return &replaced
}

func untilWithExpect(
	until *invoke.GetUntil,
	expect map[string]any,
) *invoke.GetUntil {
	if until == nil {
		return nil
	}
	replaced := *until
	replaced.Expect = expect
	return &replaced
}
