//go:build !linux

package wacogo

import "time"

type threadCPU struct {
	started time.Time
}

func NewThreadCPU() (cpu ThreadCPU) {
	return threadCPU{started: time.Now()}
}

func (cpu threadCPU) Used() (used time.Duration) {
	return time.Since(cpu.started)
}
