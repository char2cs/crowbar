package log

import (
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

type Log struct {
	store  Store
	spaces port.Spaces
}

func New(
	store Store,
	spaces port.Spaces,
) *Log {
	return &Log{store: store, spaces: spaces}
}
