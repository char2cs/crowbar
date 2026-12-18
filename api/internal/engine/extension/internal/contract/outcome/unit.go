package outcome

import "github.com/char2cs/crowbar/api/internal/engine/extension/runtime"

func Unit(
	err error,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
) {
	if err != nil {
		return BrokerFailed[runtime.Unit](err)
	}
	return Succeeded(runtime.Unit{})
}
