package invoke

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const (
	PromptWire   = "prompt"
	SessionIDKey = "session_id"
	ShellIDKey   = "shell_id"
	TextKey      = "text"
)

type CapabilitiesCalls interface {
	OutboundCall(
		d *spawn.AliasDescriptor,
		kind string,
		values map[string]string,
	) (
		wire string,
		payload map[string]string,
		ok bool,
	)
}
