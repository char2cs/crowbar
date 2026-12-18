package action

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

const emptyValues = "{}"

func Handle[V any](apply func(values V) (any, error)) guest.ActionFunc {
	return func(
		_ guest.Call,
		raw string,
	) (
		result guest.ActionResult,
		err error,
	) {
		values, err := decodeValues[V](raw)
		if err != nil {
			return guest.ActionResult{}, err
		}
		reply, err := apply(values)
		if err != nil {
			return guest.ActionResult{}, fault.AsGuest(err)
		}
		encoded, err := guest.EncodeJSON(reply)
		if err != nil {
			return guest.ActionResult{}, fmt.Errorf("review: encode reply: %w", err)
		}
		return guest.ActionResult{Value: string(encoded)}, nil
	}
}

func decodeValues[V any](raw string) (
	values V,
	err error,
) {
	if strings.TrimSpace(raw) == "" {
		raw = emptyValues
	}
	if err = guest.DecodeJSON([]byte(raw), &values); err != nil {
		return values, guest.Invalid("review: values are not valid for this action: " + err.Error())
	}
	return values, nil
}
