package handover

import (
	"slices"
	"unsafe"

	"go.bytecodealliance.org/cm"
)

func Values[T any](
	release Release,
	held cm.List[T],
) []T {
	if held.Len() == 0 {
		return nil
	}
	copied := slices.Clone(held.Slice())
	release(unsafe.Pointer(held.Data()))
	return copied
}

func Records[T any, U any](
	release Release,
	held cm.List[T],
	decode func(
		Release,
		T,
	) U,
) (decoded []U) {
	decoded = make([]U, 0, held.Len())
	if held.Len() == 0 {
		return decoded
	}
	for _, record := range held.Slice() {
		decoded = append(decoded, decode(release, record))
	}
	release(unsafe.Pointer(held.Data()))
	return decoded
}
