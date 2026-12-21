package deadletterfix

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

type ScriptedParser struct {
	Parsed canonical.Event
	Err    error
}

func (p ScriptedParser) ParseHook(
	string,
	[]byte,
	model.Channel,
) (
	canonical.Event,
	error,
) {
	return p.Parsed, p.Err
}

func ContainsReason(
	reasons []string,
	reason string,
) bool {
	for _, candidate := range reasons {
		if candidate == reason {
			return true
		}
	}
	return false
}
