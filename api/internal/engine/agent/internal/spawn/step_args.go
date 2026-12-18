package spawn

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type stepArgs struct {
	raw map[string]any
	ctx template.Ctx
}

func (a stepArgs) String(
	key string,
) string {
	return Expand(argString(a.raw[key]), a.ctx)
}

func (a stepArgs) Present(
	key string,
) bool {
	_, present := a.raw[key]
	return present
}

func argString(
	value any,
) string {
	if value == nil {
		return ""
	}
	if text, isText := value.(string); isText {
		return text
	}
	return fmt.Sprintf("%v", value)
}
