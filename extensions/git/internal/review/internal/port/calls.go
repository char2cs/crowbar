package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/render"
)

type Calls interface {
	List(topic string) []string
	Complete(
		waitID string,
		value render.ToolResult,
	) error
}
