package stream

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/emitter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/operation"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/roster"
)

type Bus interface {
	emitter.Presence
	join.Bus
	roster.Head
	operation.Head
}
