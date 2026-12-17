//go:build !linux && !(darwin && cgo)

package wacogo

func NewThreadCPU() (cpu ThreadCPU, err error) {
	return nil, ErrThreadCPUUnusable
}
