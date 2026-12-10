package agent

import (
	"io"
	"time"
)

type deadlineInput struct {
	io.WriteCloser
}

func (d deadlineInput) SetWriteDeadline(
	t time.Time,
) error {
	setter, ok := d.WriteCloser.(deadlineSetter)
	if !ok {
		return nil
	}
	return setter.SetWriteDeadline(t)
}
