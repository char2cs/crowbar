package setting

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const numberBitSize = 64

type Value struct {
	Key   Key
	Space string
	Raw   string
	Reset bool
}

func (v Value) Check(
	kind Type,
) (
	err error,
) {
	switch kind {
	case TypeBoolean:
		_, err = v.Bool()
	case TypeNumber:
		_, err = v.Number()
	case TypePath:
		_, err = v.Path()
	case TypeString:
		return nil
	default:
		return problem.New(problem.InvalidArgument, fmt.Sprintf("setting type %q is unknown", kind))
	}
	return err
}

func (v Value) Bool() (
	value bool,
	err error,
) {
	value, err = strconv.ParseBool(v.Raw)
	if err != nil {
		return false, v.invalid(TypeBoolean)
	}
	return value, nil
}

func (v Value) Number() (
	value float64,
	err error,
) {
	value, err = strconv.ParseFloat(v.Raw, numberBitSize)
	if err != nil {
		return 0, v.invalid(TypeNumber)
	}
	return value, nil
}

func (v Value) Path() (
	value string,
	err error,
) {
	if v.Raw == "" || strings.ContainsRune(v.Raw, 0) {
		return "", v.invalid(TypePath)
	}
	return v.Raw, nil
}

func (v Value) String() string { return v.Raw }

func (v Value) invalid(
	kind Type,
) *problem.Error {
	return problem.New(
		problem.InvalidArgument,
		fmt.Sprintf("setting %s: %q is not a %s", v.Key, v.Raw, kind),
	)
}
