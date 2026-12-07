package thread

import "sync"

type LiveAttached[A any] struct {
	byRunner sync.Map
}

func NewLiveAttached[A any]() *LiveAttached[A] {
	return &LiveAttached[A]{}
}

func (a *LiveAttached[A]) Set(
	runnerID string,
	view LiveAttachedView[A],
) {
	a.byRunner.Store(runnerID, view)
}

func (a *LiveAttached[A]) Get(
	runnerID string,
) (
	view LiveAttachedView[A],
	ok bool,
) {
	stored, found := a.byRunner.Load(runnerID)
	if !found {
		return view, false
	}
	view, ok = stored.(LiveAttachedView[A])
	return view, ok
}

func (a *LiveAttached[A]) TerminalSession(
	runnerID string,
) (
	sessionID string,
	ok bool,
) {
	view, ok := a.Get(runnerID)
	return view.TerminalSessionID, ok
}

func (a *LiveAttached[A]) Drop(
	runnerID string,
) {
	a.byRunner.Delete(runnerID)
}
