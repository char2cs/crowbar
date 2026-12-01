package agents

import (
	"encoding/json"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agents/internal/spec"
)

func (a *agent) ToolDenial(reason string) (string, bool) {
	ev, ok := a.spec.Events[spec.HookToolPre]
	if !ok || ev.Reply["deny"] == "" {
		return "", false
	}
	quoted, err := json.Marshal(reason)
	if err != nil {
		return "", false
	}
	return strings.Replace(ev.Reply["deny"], "{reason_json}", string(quoted), 1), true
}
