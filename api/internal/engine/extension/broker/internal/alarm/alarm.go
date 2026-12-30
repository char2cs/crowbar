package alarm

import "fmt"

func New() (
	timer Timer,
	err error,
) {
	opened, err := open()
	if err != nil {
		return nil, fmt.Errorf("alarm: %w", err)
	}
	return newKernelTimer(opened), nil
}
