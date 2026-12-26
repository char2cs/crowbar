package submission

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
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

func EncodeValue(value any) (
	encoded string,
	err error,
) {
	raw, err := codec.EncodeJSON(value)
	if err != nil {
		return "", fmt.Errorf("discard: encode reply: %w", err)
	}
	return string(raw), nil
}
