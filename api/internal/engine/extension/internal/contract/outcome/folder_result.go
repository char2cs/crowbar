package outcome

import "github.com/char2cs/crowbar/api/internal/engine/extension/runtime"

func FolderResult[O any](
	ok O,
	err error,
) (
	result runtime.Result[O, runtime.Error],
) {
	if err != nil {
		return runtime.Result[O, runtime.Error]{Err: FoldersFailure(err), Failed: true}
	}
	return runtime.Result[O, runtime.Error]{Ok: ok}
}
