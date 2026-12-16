package decoration

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type Store struct {
	atomic  Atomic
	signals port.Signaler
}

func New(
	atomic Atomic,
	signals port.Signaler,
) *Store {
	return &Store{atomic: atomic, signals: signals}
}
