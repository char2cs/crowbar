package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type HookParser interface {
	ParseHook(
		kind string,
		raw []byte,
		channel session.Channel,
	) (
		canonical.Event,
		error,
	)
}
