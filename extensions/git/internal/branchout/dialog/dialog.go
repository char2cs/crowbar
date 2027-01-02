package dialog

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

func Reply[T Options | Verdict](value T) (
	result answer.ActionResult,
	err error,
) {
	encoded, err := codec.EncodeJSON(value)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("branchout: encode reply: %w", err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
