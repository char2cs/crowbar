package where

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

func FolderResult(key string) (
	result answer.ActionResult,
	err error,
) {
	encoded, err := codec.EncodeJSON(folderValue{Folder: key})
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf("provision: encode result: %w", err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
