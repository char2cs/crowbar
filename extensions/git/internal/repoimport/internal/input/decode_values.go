package input

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/guest/codec"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

func DecodeValues[T any](raw string) (
	values T,
	err error,
) {
	if raw == "" {
		return values, nil
	}
	if err = codec.DecodeJSON([]byte(raw), &values); err != nil {
		return values, problem.Invalid(fmt.Sprintf("values: %v", err))
	}
	return values, nil
}
