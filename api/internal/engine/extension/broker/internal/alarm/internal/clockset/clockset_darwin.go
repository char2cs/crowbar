//go:build cgo

package clockset

/*
#include <notify.h>
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"
)

const noticeName = "com.apple.system.clock_set"

func Watch() (
	descriptor int,
	cancel func() error,
	err error,
) {
	name := C.CString(noticeName)
	defer C.free(unsafe.Pointer(name))
	readable, token := C.int(0), C.int(0)
	status := C.notify_register_file_descriptor(name, &readable, 0, &token)
	if status != C.NOTIFY_STATUS_OK {
		return 0, nil, fmt.Errorf("clockset: register: notify status %d", int(status))
	}
	cancel = func() error {
		return stop(int(C.notify_cancel(token)))
	}
	return int(readable), cancel, nil
}

func stop(
	status int,
) (err error) {
	if status != C.NOTIFY_STATUS_OK {
		return fmt.Errorf("clockset: cancel: notify status %d", status)
	}
	return nil
}
