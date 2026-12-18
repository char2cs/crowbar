package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

func folderResult[O any](
	ok O,
	err error,
) (
	result wit.Result[O, wit.Error],
) {
	if err != nil {
		return wit.Result[O, wit.Error]{Err: foldersFailure(err), Failed: true}
	}
	return wit.Result[O, wit.Error]{Ok: ok}
}
