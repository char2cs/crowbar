package ledger

import (
	"container/list"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type chatWriter struct {
	mu      sync.Mutex
	state   *ledger.State
	changed chan struct{}
	id      string
	users   int
	idle    *list.Element
}

func (w *chatWriter) wake() {
	if w.changed == nil {
		return
	}
	close(w.changed)
	w.changed = nil
}
