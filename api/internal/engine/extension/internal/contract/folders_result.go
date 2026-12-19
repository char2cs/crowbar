package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func folderResult[O any](
	ok O,
	err error,
) (
	result runtime.Result[O, runtime.Error],
) {
	if err != nil {
		return runtime.Result[O, runtime.Error]{Err: foldersFailure(err), Failed: true}
	}
	return runtime.Result[O, runtime.Error]{Ok: ok}
}
