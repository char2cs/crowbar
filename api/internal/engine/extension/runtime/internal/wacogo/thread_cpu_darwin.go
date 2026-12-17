//go:build darwin && cgo

package wacogo

/*
#include <mach/mach.h>

static kern_return_t crowbar_thread_cpu_nanos(mach_port_t port, long long *nanos) {
	thread_basic_info_data_t info;
	mach_msg_type_number_t count = THREAD_BASIC_INFO_COUNT;
	kern_return_t status = thread_info(port, THREAD_BASIC_INFO, (thread_info_t)&info, &count);
	if (status != KERN_SUCCESS) {
		return status;
	}
	*nanos = ((long long)info.user_time.seconds + (long long)info.system_time.seconds) * 1000000000LL
		+ ((long long)info.user_time.microseconds + (long long)info.system_time.microseconds) * 1000LL;
	return KERN_SUCCESS;
}
*/
import "C"

import (
	"fmt"
	"runtime"
	"time"
)

type threadCPU struct {
	port C.mach_port_t
}

func NewThreadCPU() (cpu ThreadCPU, err error) {
	handle := &threadCPU{port: C.mach_thread_self()}
	runtime.SetFinalizer(handle, func(owner *threadCPU) {
		C.mach_port_deallocate(C.mach_task_self_, owner.port)
	})
	if _, err = handle.Used(); err != nil {
		return nil, err
	}
	return handle, nil
}

func (cpu *threadCPU) Used() (used time.Duration, err error) {
	var nanos C.longlong
	if status := C.crowbar_thread_cpu_nanos(cpu.port, &nanos); status != C.KERN_SUCCESS {
		return 0, fmt.Errorf("%w: thread_info status %d", ErrThreadCPU, int(status))
	}
	return time.Duration(nanos), nil
}
