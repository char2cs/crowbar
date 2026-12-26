package runproc

import (
	"bytes"
	"context"
	"errors"
)

var ErrOutputLimit = errors.New("agents: provider command exceeded its output limit")

type boundedBuffer struct {
	buf      bytes.Buffer
	budget   *outputBudget
	exceeded bool
	cancel   context.CancelFunc
}

func newBoundedBuffer(
	budget *outputBudget,
	cancel context.CancelFunc,
) *boundedBuffer {
	return &boundedBuffer{budget: budget, cancel: cancel}
}

func (b *boundedBuffer) Write(
	p []byte,
) (
	int,
	error,
) {
	if b.exceeded {
		return 0, ErrOutputLimit
	}
	accepted, exceeded := b.budget.consume(len(p))
	if accepted > 0 {
		b.buf.Write(p[:accepted])
	}
	if exceeded {
		b.exceeded = true
		b.cancel()
		return accepted, ErrOutputLimit
	}
	return accepted, nil
}

func (b *boundedBuffer) Bytes() []byte {
	return append([]byte(nil), b.buf.Bytes()...)
}

func (b *boundedBuffer) Exceeded() bool { return b.exceeded }
