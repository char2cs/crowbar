package witresult

import (
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func Succeeded[O any](
	ok O,
) (
	result witabi.Result[O, wittypes.Error],
) {
	return witabi.Result[O, wittypes.Error]{Ok: ok}
}

func Failed[O any](
	cause error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	return witabi.Result[O, wittypes.Error]{Failed: true, Err: importFailure(cause)}
}

func Settled2[O any](
	ok O,
	cause error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	if cause != nil {
		return Failed[O](cause)
	}
	return Succeeded(ok)
}

func SettledUnit(
	cause error,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
) {
	return Settled2(witabi.Unit{}, cause)
}
