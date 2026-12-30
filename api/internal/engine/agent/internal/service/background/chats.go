package background

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background/internal/reading"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background/internal/starting"
)

type Chats interface {
	Starter
	Halter
	Reader
	Catalog
}

func New(
	deps Deps,
) Chats {
	return struct {
		starting.Starting
		reading.Reading
	}{starting.New(deps.Starting), reading.New(deps.Reading)}
}
