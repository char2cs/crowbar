package decoration

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
)

type Store struct {
	atomic  Atomic
	signals signal.Sender
}

func New(
	atomic Atomic,
	signals signal.Sender,
) *Store {
	return &Store{atomic: atomic, signals: signals}
}
