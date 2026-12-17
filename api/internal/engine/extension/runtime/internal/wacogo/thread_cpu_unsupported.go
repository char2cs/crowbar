//go:build !linux && !darwin

package wacogo

func NewThreadCPU() (
	cpu ThreadCPU,
	err error,
) {
	return nil, ErrThreadCPUUnusable
}
