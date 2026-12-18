package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

func succeeded[O any](
	ok O,
) (
	result wit.Result[O, wit.Error],
) {
	return wit.Result[O, wit.Error]{Ok: ok}
}

func failed[O any](
	cause error,
) (
	result wit.Result[O, wit.Error],
) {
	return wit.Result[O, wit.Error]{Failed: true, Err: importFailure(cause)}
}

func settled2[O any](
	ok O,
	cause error,
) (
	result wit.Result[O, wit.Error],
) {
	if cause != nil {
		return failed[O](cause)
	}
	return succeeded(ok)
}

func settledUnit(
	cause error,
) (
	result wit.Result[wit.Unit, wit.Error],
) {
	return settled2(wit.Unit{}, cause)
}
