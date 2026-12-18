package attached

import "sync"

type Attached[A any] struct {
	byRunner sync.Map
}

func NewAttached[A any]() *Attached[A] {
	return &Attached[A]{}
}

func (a *Attached[A]) Set(
	runnerID string,
	view AttachedView[A],
) {
	a.byRunner.Store(runnerID, view)
}

func (a *Attached[A]) Get(
	runnerID string,
) (
	view AttachedView[A],
	ok bool,
) {
	stored, found := a.byRunner.Load(runnerID)
	if !found {
		return view, false
	}
	view, ok = stored.(AttachedView[A])
	return view, ok
}

func (a *Attached[A]) TerminalSession(
	runnerID string,
) (
	sessionID string,
	ok bool,
) {
	view, ok := a.Get(runnerID)
	return view.TerminalSessionID, ok
}

func (a *Attached[A]) Drop(
	runnerID string,
) {
	a.byRunner.Delete(runnerID)
}
