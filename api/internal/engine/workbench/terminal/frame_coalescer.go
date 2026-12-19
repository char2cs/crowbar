package terminal

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	maxCoalesceBytes = 256 * 1024
	frameBufferBytes = 64 * 1024
)

type frameCoalescer struct {
	frames  <-chan session.OutputFrame
	pending *session.OutputFrame
	buf     []byte
}

func newFrameCoalescer(
	frames <-chan session.OutputFrame,
) *frameCoalescer {
	return &frameCoalescer{frames: frames, buf: make([]byte, 0, frameBufferBytes)}
}

func (c *frameCoalescer) next() (
	payload []byte,
	ok bool,
) {
	frame, ok := c.receive()
	if !ok {
		return nil, false
	}
	if frame.Snapshot {
		return c.start(FrameSnapshot, frame.Data), true
	}
	c.start(FrameOutput, frame.Data)
	c.drain()
	return c.buf, true
}

func (c *frameCoalescer) receive() (
	frame session.OutputFrame,
	ok bool,
) {
	if c.pending == nil {
		frame, ok = <-c.frames
		return frame, ok
	}
	frame = *c.pending
	c.pending = nil
	return frame, true
}

func (c *frameCoalescer) start(
	tag byte,
	data []byte,
) []byte {
	c.buf = append(append(c.buf[:0], tag), data...)
	return c.buf
}

func (c *frameCoalescer) drain() {
	for len(c.buf) < maxCoalesceBytes {
		if !c.absorbNext() {
			return
		}
	}
}

func (c *frameCoalescer) absorbNext() bool {
	select {
	case next, ok := <-c.frames:
		return ok && c.absorb(next)
	default:
		return false
	}
}

func (c *frameCoalescer) absorb(
	next session.OutputFrame,
) bool {
	if next.Snapshot {
		c.pending = &next
		return false
	}
	c.buf = append(c.buf, next.Data...)
	return true
}
