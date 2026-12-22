package stream

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
)

type Bus interface {
	presence.Emitter
	join.Bus
	read.Head
}
