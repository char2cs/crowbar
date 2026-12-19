//go:build !linux && !darwin

package cpu

import "errors"

var ErrThreadUnusable = errors.New("thread cpu clock unsupported on this platform")

func New() (
	cpu Thread,
	err error,
) {
	return nil, ErrThreadUnusable
}
