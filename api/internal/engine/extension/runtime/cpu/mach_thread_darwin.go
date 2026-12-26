package cpu

/*
#include <mach/mach.h>
#include <pthread.h>

static mach_port_t current_thread(void) {
	return pthread_mach_thread_np(pthread_self());
}

static kern_return_t thread_usage(mach_port_t thread, thread_basic_info_data_t *info) {
	mach_msg_type_number_t count = THREAD_BASIC_INFO_COUNT;
	return thread_info(thread, THREAD_BASIC_INFO, (thread_info_t)info, &count);
}
*/
import "C"

import (
	"errors"
	"fmt"
	"time"
)

var errThreadInfo = errors.New("cpu: thread_info failed")

type machThread struct {
	port C.mach_port_t
}

func New() (
	cpu Thread,
	err error,
) {
	probe := machThread{port: C.current_thread()}
	if _, err = probe.Used(); err != nil {
		return nil, err
	}
	return probe, nil
}

func (cpu machThread) Used() (
	used time.Duration,
	err error,
) {
	var info C.thread_basic_info_data_t
	if status := C.thread_usage(cpu.port, &info); status != C.KERN_SUCCESS {
		return 0, fmt.Errorf("%w: status %d", errThreadInfo, int(status))
	}
	return elapsed(info.user_time) + elapsed(info.system_time), nil
}

func elapsed(
	spent C.time_value_t,
) time.Duration {
	return time.Duration(spent.seconds)*time.Second + time.Duration(spent.microseconds)*time.Microsecond
}
