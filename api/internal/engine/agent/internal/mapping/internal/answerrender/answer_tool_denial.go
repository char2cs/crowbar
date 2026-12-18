package answerrender

import (
	"encoding/json"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	denyDecision            = "deny"
	denialReasonPlaceholder = "{reason_json}"
)

func (r AnswerRenderer) ToolDenial(reason string) (
	stdout string,
	ok bool,
) {
	event, declared := r.descriptor.Events[descriptor.HookToolPre]
	template := event.Reply[denyDecision]
	if !declared || template == "" {
		return "", false
	}
	quoted, err := json.Marshal(reason)
	if err != nil {
		return "", false
	}
	return strings.Replace(template, denialReasonPlaceholder, string(quoted), 1), true
}
