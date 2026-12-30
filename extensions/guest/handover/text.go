package handover

import (
	"strings"
	"unsafe"

	"go.bytecodealliance.org/cm"
)

func Text[T ~string](
	release Release,
	held T,
) T {
	if len(held) == 0 {
		return ""
	}
	copied := T(strings.Clone(string(held)))
	release(unsafe.Pointer(unsafe.StringData(string(held))))
	return copied
}

func Optional[T ~string](
	release Release,
	option cm.Option[T],
) *string {
	held := option.Some()
	if held == nil {
		return nil
	}
	copied := string(Text(release, *held))
	return &copied
}

func Pair(
	release Release,
	held [2]string,
) [2]string {
	return [2]string{Text(release, held[0]), Text(release, held[1])}
}
