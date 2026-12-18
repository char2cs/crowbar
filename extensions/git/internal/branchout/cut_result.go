package branchout

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

type cutResult struct {
	Note string `json:"note"`
}

func noteResult(note string) (
	result answer.ActionResult,
	err error,
) {
	encoded, err := codec.EncodeJSON(cutResult{Note: note})
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("branchout: encode result: %w", err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
