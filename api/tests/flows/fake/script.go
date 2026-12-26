package fake

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"

	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"

	"gopkg.in/yaml.v3"
)

var ErrEmptyScript = errors.New("script: no steps")

type Script struct {
	Description   string          `yaml:"description"`
	Composer      *Composer       `yaml:"composer"`
	RefusalDialog string          `yaml:"refusal_dialog"`
	Steps         []sequence.Step `yaml:"steps"`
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
	return sequence.ValidateSteps(s.Steps)
}
