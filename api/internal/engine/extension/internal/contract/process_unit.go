package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func unit(
	err error,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
) {
	if err != nil {
		return brokerFailed[runtime.Unit](err)
	}
	return succeeded(runtime.Unit{})
}
