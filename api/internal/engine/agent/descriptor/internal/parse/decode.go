package parse

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
)

type YAMLError struct {
	Err error
}

func (e *YAMLError) Error() string {
	return e.Err.Error()
}

func (e *YAMLError) Unwrap() error {
	return e.Err
}

func decodeDescriptor(raw []byte) (
	*spec.Descriptor,
	error,
) {
	var d spec.Descriptor
	if err := yaml.Unmarshal(raw, &d); err != nil {
		return nil, decodeFailure(raw, err)
	}
	if d.ID == "" {
		return nil, text.ErrMissingID
	}
	return &d, nil
}

func decodeFailure(
	raw []byte,
	err error,
) error {
	var glyph *decode.AlternationGlyphError
	if !errors.As(err, &glyph) {
		return &YAMLError{Err: fmt.Errorf("descriptor: parse: %w", err)}
	}
	id, idErr := probeID(raw)
	return errors.Join(fmt.Errorf("descriptor %q: %w", id, glyph), idErr)
}

func probeID(raw []byte) (
	string,
	error,
) {
	var probe struct {
		ID string `yaml:"id"`
	}
	if err := yaml.Unmarshal(raw, &probe); err != nil {
		return "", fmt.Errorf("descriptor: read id: %w", err)
	}
	return probe.ID, nil
}

func wrapDescriptor(err error) error {
	return fmt.Errorf("descriptor: %w", err)
}
