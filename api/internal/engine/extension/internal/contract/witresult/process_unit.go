package witresult

import (
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func Unit(
	err error,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
) {
	if err != nil {
		return BrokerFailed[witabi.Unit](err)
	}
	return Succeeded(witabi.Unit{})
}
