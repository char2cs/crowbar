//go:build !wasip2

package handover

import "unsafe"

func Free(unsafe.Pointer) {}
