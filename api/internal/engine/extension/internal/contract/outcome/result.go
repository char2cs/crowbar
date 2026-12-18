package outcome

import "github.com/char2cs/crowbar/api/internal/engine/extension/runtime"

func Succeeded[O any](
	ok O,
) (
	result runtime.Result[O, runtime.Error],
) {
	return runtime.Result[O, runtime.Error]{Ok: ok}
}

func Failed[O any](
	cause error,
) (
	result runtime.Result[O, runtime.Error],
) {
	return runtime.Result[O, runtime.Error]{Failed: true, Err: importFailure(cause)}
}

func Settled2[O any](
	ok O,
	cause error,
) (
	result runtime.Result[O, runtime.Error],
) {
	if cause != nil {
		return Failed[O](cause)
	}
	return Succeeded(ok)
}

func SettledUnit(
	cause error,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
) {
	return Settled2(runtime.Unit{}, cause)
}
