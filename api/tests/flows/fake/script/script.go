package script

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"

	"gopkg.in/yaml.v3"
)

var ErrEmptyScript = errors.New("script: no steps")

type Script struct {
	Description string    `yaml:"description"`
	Composer    *Composer `yaml:"composer"`
	Steps       []Step    `yaml:"steps"`
}

func Parse(
	data []byte,
) (
	parsed Script,
	err error,
) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err = decoder.Decode(&parsed); err != nil {
		return Script{}, fmt.Errorf("parse script: %w", err)
	}
	if err = parsed.Validate(); err != nil {
		return Script{}, err
	}
	return parsed, nil
}

func Load(
	fsys fs.FS,
	name string,
) (
	parsed Script,
	err error,
) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Script{}, fmt.Errorf("load script: %s: %w", name, err)
	}
	parsed, err = Parse(data)
	if err != nil {
		return Script{}, fmt.Errorf("load script: %s: %w", name, err)
	}
	return parsed, nil
}

func (s Script) Validate() error {
	if len(s.Steps) == 0 {
		return fmt.Errorf("validate steps: %w", ErrEmptyScript)
	}
	return validateSteps(s.Steps)
}

func validateSteps(steps []Step) error {
	for _, step := range steps {
		if err := step.Validate(); err != nil {
			return err
		}
	}
	return nil
}
