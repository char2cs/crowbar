//go:build wasip2

package handover

/*
void *cabi_realloc(void *ptr, void *old_size, void *align, void *new_size);
*/
import "C"

import "unsafe"

func Free(held unsafe.Pointer) {
	C.cabi_realloc(held, nil, nil, nil)
}
