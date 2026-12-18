package surface

import (
	"errors"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakecall "github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	call "github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"go.bytecodealliance.org/cm"
)

type tcallCompleteResult = cm.Result[witcalls.Error, struct{}, witcalls.Error]

func tcallDecodeResult(value witcalls.ToolResult) (decoded turn.ToolResult) {
	decoded = turn.ToolResult{Text: value.Text, IsError: value.IsError}
	for _, image := range value.Images.Slice() {
		decoded.Images = append(decoded.Images, turn.ToolImage{Name: image.F0, Data: image.F1.Slice()})
	}
	return decoded
}

func tcallEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fakefault.KindNotFound:
		return types.ErrorNotFound(fault.Message)
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func CallTable(source *fakecall.Calls) call.Imports {
	return call.Imports{
		Pending: func(
			timeoutMs uint64,
			onTimeout witcalls.ToolResult,
			topic string,
		) string {
			return source.Pending(timeoutMs, tcallDecodeResult(onTimeout), topic)
		},
		Complete: func(
			waitID string,
			value witcalls.ToolResult,
		) tcallCompleteResult {
			err := source.Complete(waitID, tcallDecodeResult(value))
			if err != nil {
				return cm.Err[tcallCompleteResult](tcallEncodeFault(err))
			}
			return cm.OK[tcallCompleteResult](struct{}{})
		},
		List: func(topic string) cm.List[string] {
			return cm.ToList(source.List(topic))
		},
	}
}
