package contract

import (
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func succeeded[O any](
	ok O,
) (
	result witabi.Result[O, wittypes.Error],
) {
	return witabi.Result[O, wittypes.Error]{Ok: ok}
}

func failed[O any](
	cause error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	return witabi.Result[O, wittypes.Error]{Failed: true, Err: importFailure(cause)}
}

func settled2[O any](
	ok O,
	cause error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	if cause != nil {
		return failed[O](cause)
	}
	return succeeded(ok)
}

func settledUnit(
	cause error,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
) {
	return settled2(witabi.Unit{}, cause)
}
