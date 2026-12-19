package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func succeeded[O any](
	ok O,
) (
	result runtime.Result[O, runtime.Error],
) {
	return runtime.Result[O, runtime.Error]{Ok: ok}
}

func failed[O any](
	cause error,
) (
	result runtime.Result[O, runtime.Error],
) {
	return runtime.Result[O, runtime.Error]{Failed: true, Err: importFailure(cause)}
}

func settled2[O any](
	ok O,
	cause error,
) (
	result runtime.Result[O, runtime.Error],
) {
	if cause != nil {
		return failed[O](cause)
	}
	return succeeded(ok)
}

func settledUnit(
	cause error,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
) {
	return settled2(runtime.Unit{}, cause)
}
