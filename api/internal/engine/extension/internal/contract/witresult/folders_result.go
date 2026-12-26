package witresult

import (
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func FolderResult[O any](
	ok O,
	err error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	if err != nil {
		return witabi.Result[O, wittypes.Error]{Err: FoldersFailure(err), Failed: true}
	}
	return witabi.Result[O, wittypes.Error]{Ok: ok}
}
