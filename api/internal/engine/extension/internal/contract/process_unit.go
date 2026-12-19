package contract

import (
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func unit(
	err error,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
) {
	if err != nil {
		return brokerFailed[witabi.Unit](err)
	}
	return succeeded(witabi.Unit{})
}
