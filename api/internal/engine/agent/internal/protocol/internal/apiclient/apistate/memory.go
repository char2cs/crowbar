package apistate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/identity"
)

const SessionKey = "session_id"

type Memory struct {
	identity.Identity
	identity.Birth
	frame.Merger
	frame.Capture
	hold.Keeper
}
