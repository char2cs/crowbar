//go:build darwin && !cgo

package clockset

import "errors"

func Watch() (
	descriptor int,
	cancel func() error,
	err error,
) {
	return 0, nil, errors.New("clockset: register: needs cgo")
}
