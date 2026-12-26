package refuse

import (
	"errors"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	LinePrefix       = "line "
	lineSeparator    = ": "
	unknownPrefix    = "field "
	unknownSuffix    = " not found"
	reasonEmpty      = "the manifest is empty"
	reasonUnknownKey = "unknown key at line %s"
)

func Classify(err error) error {
	if errors.Is(err, io.EOF) {
		return Reject(KeyDocument, reasonEmpty)
	}
	var already BadPackage
	if errors.As(err, &already) {
		return already
	}
	var typed *yaml.TypeError
	if errors.As(err, &typed) && len(typed.Errors) > 0 {
		return fromTypeError(typed.Errors[0])
	}
	return Reject(KeyDocument, err.Error())
}

func fromTypeError(entry string) error {
	line, message, found := strings.Cut(strings.TrimPrefix(entry, LinePrefix), lineSeparator)
	if !found {
		return Reject(KeyDocument, entry)
	}
	if name, unknown := unknownField(message); unknown {
		return Rejectf(name, reasonUnknownKey, line)
	}
	return Reject(LinePrefix+line, message)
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
