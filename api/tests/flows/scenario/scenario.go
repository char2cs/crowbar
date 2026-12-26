package scenario

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

const fileExtension = ".yaml"

var (
	ErrEmptySection = errors.New("scenario: empty section")
	ErrPathMismatch = errors.New("scenario: file path does not match the id")
)

type Scenario struct {
	ID       kind.ID             `yaml:"id"`
	Surfaces []kind.Surface      `yaml:"surfaces"`
	Variants []condition.Variant `yaml:"variants"`
	Tags     []kind.Tag          `yaml:"tags"`
	Given    []arrange.Fixture   `yaml:"given"`
	When     []script.Step       `yaml:"when"`
	Then     []script.Check      `yaml:"then"`
	Ports    []string            `yaml:"-"`
}

func Parse(
	data []byte,
) (
	parsed Scenario,
	err error,
) {
	if err = scan(data); err != nil {
		return Scenario{}, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err = decoder.Decode(&parsed); err != nil {
		return Scenario{}, fmt.Errorf("parse scenario: %w", err)
	}
	parsed = parsed.withStepIDs()
	if err = parsed.Validate(); err != nil {
		return Scenario{}, err
	}
	if err = checkReferences(data, parsed); err != nil {
		return Scenario{}, err
	}
	if parsed.Ports, err = portNames(data); err != nil {
		return Scenario{}, fmt.Errorf("parse scenario: ports: %w", err)
	}
	return parsed, nil
}

func Load(
	fsys fs.FS,
	name string,
) (
	parsed Scenario,
	err error,
) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Scenario{}, fmt.Errorf("load scenario: %s: %w", name, err)
	}
	parsed, err = Parse(data)
	if err != nil {
		return Scenario{}, fmt.Errorf("load scenario: %s: %w", name, err)
	}
	fileMatches := path.Base(name) == string(parsed.ID)+fileExtension
	areaMatches := path.Base(path.Dir(name)) == parsed.ID.Area()
	if !fileMatches || !areaMatches {
		return Scenario{}, fmt.Errorf("load scenario: %s: id %s: %w", name, parsed.ID, ErrPathMismatch)
	}
	return parsed, nil
}

func (s Scenario) Validate() error {
	if err := s.validateHeader(); err != nil {
		return err
	}
	if err := s.validateGiven(); err != nil {
		return err
	}
	return s.validateBody()
}

func (s Scenario) validateHeader() error {
	if err := s.ID.Validate(); err != nil {
		return err
	}
	if len(s.Surfaces) == 0 {
		return fmt.Errorf("validate surfaces: %w", ErrEmptySection)
	}
	for _, surface := range s.Surfaces {
		if err := surface.Validate(); err != nil {
			return err
		}
	}
	for _, tag := range s.Tags {
		if err := tag.Validate(); err != nil {
			return err
		}
	}
	return s.validateVariants()
}

func (s Scenario) validateOnlyIn(
	id string,
	onlyIn []condition.Variant,
) error {
	for _, variant := range onlyIn {
		if !slices.Contains(s.Variants, variant) {
			return fmt.Errorf("validate step %q: only-in %q: %w", id, string(variant), invoke.ErrUnlistedVariant)
		}
	}
	return nil
}

func (s Scenario) ChecksOn(
	surface kind.Surface,
) bool {
	return slices.ContainsFunc(s.Then, func(check script.Check) bool { return check.AppliesTo(surface) })
}

func (s Scenario) Real() bool {
	return slices.Contains(s.Tags, kind.TagReal)
}

func (s Scenario) validateVariants() error {
	for _, variant := range s.Variants {
		if err := variant.Validate(); err != nil {
			return err
		}
	}
	restarts := slices.Contains(s.Variants, condition.VariantShellRestart)
	if restarts && !slices.Contains(s.Surfaces, kind.SurfaceShell) {
		return fmt.Errorf("validate variant %q: %w", string(condition.VariantShellRestart), kind.ErrSurfaceNotDeclared)
	}
	return s.validateRestartSteps()
}

func (s Scenario) validateBody() error {
	if len(s.When) == 0 || len(s.Then) == 0 {
		return fmt.Errorf("validate when and then: %w", ErrEmptySection)
	}
	for _, step := range s.When {
		if err := step.Validate(s.Surfaces); err != nil {
			return err
		}
	}
	for _, check := range s.Then {
		if err := check.Validate(s.Surfaces); err != nil {
			return err
		}
	}
	if err := s.validateStepLinks(); err != nil {
		return err
	}
	return s.validateOverrides()
}

func (s Scenario) validateOverrides() error {
	var calls []*invoke.Call
	for _, step := range s.When {
		if err := s.validateOnlyIn(step.ID, step.OnlyIn); err != nil {
			return err
		}
		calls = append(calls, step.Calls()...)
		for version := range step.Versions {
			calls = append(calls, step.ForVersion(version).Calls()...)
		}
	}
	for _, check := range s.Then {
		if err := s.validateOnlyIn("then", check.OnlyIn); err != nil {
			return err
		}
		if check.Get != nil {
			calls = append(calls, check.Get)
		}
	}
	for _, call := range calls {
		if err := call.ValidateOverrides(s.Variants); err != nil {
			return err
		}
	}
	return nil
}

func (s Scenario) ForVariant(
	variant condition.Variant,
	version daemon.APIVersion,
) Scenario {
	s.When = slices.DeleteFunc(slices.Clone(s.When), func(step script.Step) bool { return !step.RunsIn(variant) })
	for index := range s.When {
		s.When[index] = s.When[index].ForVersion(version).ForVariant(variant)
	}
	s.Then = slices.DeleteFunc(slices.Clone(s.Then), func(check script.Check) bool { return !check.RunsIn(variant) })
	for index := range s.Then {
		s.Then[index].Get = invoke.ResolvedCall(s.Then[index].Get, variant)
	}
	return s
}
