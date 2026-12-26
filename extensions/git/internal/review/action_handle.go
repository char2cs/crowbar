package review

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
)

const emptyValues = "{}"

func handle[V any](apply func(owner string, values V) (any, error)) route.ActionFunc {
	return func(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	) {
		values, err := decodeValues[V](raw)
		if err != nil {
			return answer.ActionResult{}, err
		}
		reply, err := apply(ownedKey(call), values)
		if err != nil {
			return answer.ActionResult{}, fault.AsGuest(err)
		}
		encoded, err := codec.EncodeJSON(reply)
		if err != nil {
			return answer.ActionResult{}, fmt.Errorf("review: encode reply: %w", err)
		}
		return answer.ActionResult{Value: string(encoded)}, nil
	}
}

func decodeValues[V any](raw string) (
	values V,
	err error,
) {
	if strings.TrimSpace(raw) == "" {
		raw = emptyValues
	}
	if err = codec.DecodeJSON([]byte(raw), &values); err != nil {
		return values, problem.Invalid("review: values are not valid for this action: " + err.Error())
	}
	return values, nil
}

func ownedKey(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}
