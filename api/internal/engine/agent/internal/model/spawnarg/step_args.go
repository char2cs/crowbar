package spawnarg

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type StepArgs struct {
	Raw map[string]any
	Ctx template.Values
}

func (a StepArgs) String(
	key string,
) string {
	return Expand(argString(a.Raw[key]), a.Ctx)
}

func (a StepArgs) Present(
	key string,
) bool {
	_, present := a.Raw[key]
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
