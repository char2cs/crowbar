package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type HookParser interface {
	ParseHook(
		kind string,
		raw []byte,
		channel model.Channel,
	) (
		model.CanonicalEvent,
		error,
	)
}
