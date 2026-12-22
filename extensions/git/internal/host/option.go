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

func Pointer[T any](option cm.Option[T]) *T {
	held := option.Some()
	if held == nil {
		return nil
	}
	copied := *held
	return &copied
}

func TextPointer[T ~string](option cm.Option[T]) *string {
	held := option.Some()
	if held == nil {
		return nil
	}
	text := string(*held)
	return &text
}
