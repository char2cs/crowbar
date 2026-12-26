package provider

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

func Decode[T any](data string) (
	item T,
	err error,
) {
	if err = codec.DecodeJSON([]byte(data), &item); err != nil {
		return item, fmt.Errorf("unmarshal: %w", err)
	}
	return item, nil
}
