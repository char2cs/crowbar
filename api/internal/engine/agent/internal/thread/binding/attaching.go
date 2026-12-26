package binding

import "sync"

type attaching[A any] struct {
	byRunner sync.Map
}

func NewAttached[A any]() Attached[A] {
	return &attaching[A]{}
}

func (a *attaching[A]) Set(
	runnerID string,
	view AttachedView[A],
) {
	a.byRunner.Store(runnerID, view)
}

func (a *attaching[A]) Get(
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

func (a *attaching[A]) Drop(
	runnerID string,
) {
	a.byRunner.Delete(runnerID)
}
