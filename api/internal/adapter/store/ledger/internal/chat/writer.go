package chat

import (
	"container/list"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Writer struct {
	sync.Mutex
	State *ledger.State

	id      string
	changed chan struct{}
	users   int
	idle    *list.Element
}

func (w *Writer) Changed() <-chan struct{} {
	if w.changed == nil {
		w.changed = make(chan struct{})
	}
	return w.changed
}

func (w *Writer) Wake() {
	if w.changed == nil {
		return
	}
	close(w.changed)
	w.changed = nil
}
