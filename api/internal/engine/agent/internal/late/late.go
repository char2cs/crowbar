package late

import "sync/atomic"

type Late[T any] struct {
	value atomic.Pointer[T]
}

func (l *Late[T]) Bind(
	value T,
) {
	l.value.Store(&value)
}

func (l *Late[T]) Get() (
	value T,
	err error,
) {
	bound := l.value.Load()
	if bound == nil {
		return value, ErrUnbound
	}
	return *bound, nil
}
