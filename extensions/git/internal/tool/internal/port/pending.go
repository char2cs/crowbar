package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type Pending interface {
	Pending(
		timeoutMS uint64,
		onTimeout guest.ToolResult,
		topic string,
	) (
		waitID string,
		err error,
	)
}
