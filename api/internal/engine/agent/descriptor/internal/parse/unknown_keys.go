package parse

import (
	"bytes"
	"errors"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func UnknownKeys(raw []byte) []string {
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	var d spec.Descriptor
	var typeErr *yaml.TypeError
	if !errors.As(decoder.Decode(&d), &typeErr) {
		return nil
	}
	return typeErr.Errors
}
