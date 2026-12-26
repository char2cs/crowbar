package hook

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

type Parser interface {
	ParseHook(
		kind string,
		raw []byte,
		channel model.Channel,
	) (
		canonical.Event,
		error,
	)
}
