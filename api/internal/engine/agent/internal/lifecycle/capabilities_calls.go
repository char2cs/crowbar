package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"

const (
	promptWire   = "prompt"
	sessionIDKey = "session_id"
	shellIDKey   = "shell_id"
	textKey      = "text"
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
