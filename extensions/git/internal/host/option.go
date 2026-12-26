package host

import "go.bytecodealliance.org/cm"

func Some[T any](value *T) cm.Option[T] {
	if value == nil {
		return cm.None[T]()
	}
	return cm.Some(*value)
}

func SomeText[T ~string](text *string) cm.Option[T] {
	if text == nil {
		return cm.None[T]()
	}
	return cm.Some(T(*text))
}
