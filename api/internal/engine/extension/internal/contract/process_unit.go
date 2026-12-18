package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

func unit(
	err error,
) (
	result wit.Result[wit.Unit, wit.Error],
) {
	if err != nil {
		return brokerFailed[wit.Unit](err)
	}
	return succeeded(wit.Unit{})
}
