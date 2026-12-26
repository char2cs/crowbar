package call

import (
	render "github.com/char2cs/crowbar/extensions/git/internal/review/render"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
)

type Waits interface {
	Pending(
		timeoutMS uint64,
		onTimeout answer.ToolResult,
		topic string,
	) (
		waitID string,
		err error,
	)
	List(topic string) []string
	Complete(
		waitID string,
		value render.ToolResult,
	) error
}
