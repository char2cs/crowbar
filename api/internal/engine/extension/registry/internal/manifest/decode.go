package manifest

import (
	"bytes"
	"errors"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	linePrefix       = "line "
	lineSeparator    = ": "
	unknownPrefix    = "field "
	unknownSuffix    = " not found"
	reasonEmpty      = "the manifest is empty"
	reasonOneDoc     = "the manifest must be one YAML document"
	reasonUnknownKey = "unknown key at line %s"
)

func decode(data []byte) (
	parsed Manifest,
	err error,
) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err = decoder.Decode(&parsed); err != nil {
		return Manifest{}, classify(err)
	}
	if err = decoder.Decode(&yaml.Node{}); !errors.Is(err, io.EOF) {
		return Manifest{}, reject(keyDocument, reasonOneDoc)
	}
	return parsed, nil
}

func classify(err error) error {
	if errors.Is(err, io.EOF) {
		return reject(keyDocument, reasonEmpty)
	}
	var already BadPackage
	if errors.As(err, &already) {
		return already
	}
	var typed *yaml.TypeError
	if errors.As(err, &typed) && len(typed.Errors) > 0 {
		return fromTypeError(typed.Errors[0])
	}
	return reject(keyDocument, err.Error())
}

func fromTypeError(entry string) error {
	line, message, found := strings.Cut(strings.TrimPrefix(entry, linePrefix), lineSeparator)
	if !found {
		return reject(keyDocument, entry)
	}
	if name, unknown := unknownField(message); unknown {
		return rejectf(name, reasonUnknownKey, line)
	}
	return reject(linePrefix+line, message)
}

func unknownField(message string) (
	name string,
	unknown bool,
) {
	rest, found := strings.CutPrefix(message, unknownPrefix)
	if !found {
		return "", false
	}
	name, _, found = strings.Cut(rest, unknownSuffix)
	return name, found
}
