package branchout

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type cutResult struct {
	Note string `json:"note"`
}

func noteResult(note string) (
	result guest.ActionResult,
	err error,
) {
	encoded, err := json.Marshal(cutResult{Note: note})
	if err != nil {
		return guest.ActionResult{}, fmt.Errorf("branchout: encode result: %w", err)
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}
