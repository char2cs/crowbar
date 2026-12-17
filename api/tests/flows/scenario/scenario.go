package scenario

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"

	"gopkg.in/yaml.v3"
)

const fileExtension = ".yaml"

var (
	ErrEmptySection = errors.New("scenario: empty section")
	ErrPathMismatch = errors.New("scenario: file path does not match the id")
)

type Scenario struct {
	ID       ID        `yaml:"id"`
	Surfaces []Surface `yaml:"surfaces"`
	Variants []Variant `yaml:"variants"`
	Tags     []Tag     `yaml:"tags"`
	Given    []Fixture `yaml:"given"`
	When     []Step    `yaml:"when"`
	Then     []Check   `yaml:"then"`
	Ports    []string  `yaml:"-"`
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

func (s Scenario) Real() bool {
	return slices.Contains(s.Tags, TagReal)
}

func (s Scenario) validateVariants() error {
	for _, variant := range s.Variants {
		if err := variant.Validate(); err != nil {
			return err
		}
	}
	restarts := slices.Contains(s.Variants, VariantShellRestart)
	if restarts && !slices.Contains(s.Surfaces, SurfaceShell) {
		return fmt.Errorf("validate variant %q: %w", string(VariantShellRestart), ErrSurfaceNotDeclared)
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
