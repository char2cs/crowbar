package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
)

type Pending interface {
	Pending(
		timeoutMS uint64,
		onTimeout answer.ToolResult,
		topic string,
	) (
		waitID string,
		err error,
	)
}
