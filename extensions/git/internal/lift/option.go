package lift

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

func Some[T any](value *T) cm.Option[T] {
	if value == nil {
		return cm.None[T]()
	}
	return cm.Some(*value)
}

func SomeKey(key *string) cm.Option[types.FolderKey] {
	if key == nil {
		return cm.None[types.FolderKey]()
	}
	return cm.Some(types.FolderKey(*key))
}

func Pointer[T any](option cm.Option[T]) *T {
	held := option.Some()
	if held == nil {
		return nil
	}
	copied := *held
	return &copied
}

func KeyPointer(option cm.Option[types.FolderKey]) *string {
	held := option.Some()
	if held == nil {
		return nil
	}
	key := string(*held)
	return &key
}
