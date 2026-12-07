package setting

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Type string

const (
	TypeBoolean Type = "boolean"
	TypeString  Type = "string"
	TypeNumber  Type = "number"
	TypePath    Type = "path"
)

func ParseType(
	raw string,
) (
	kind Type,
	err error,
) {
	switch Type(raw) {
	case TypeBoolean, TypeString, TypeNumber, TypePath:
		return Type(raw), nil
	}
	return "", problem.New(
		problem.InvalidArgument,
		fmt.Sprintf("setting type %q must be %s, %s, %s or %s", raw, TypeBoolean, TypeString, TypeNumber, TypePath),
	)
}

func (t Type) String() string { return string(t) }
