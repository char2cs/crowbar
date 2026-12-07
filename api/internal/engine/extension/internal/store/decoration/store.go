package decoration

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type Store struct {
	atomic  Atomic
	emitter port.Emitter
}

func New(
	atomic Atomic,
	emitter port.Emitter,
) *Store {
	return &Store{atomic: atomic, emitter: emitter}
}
