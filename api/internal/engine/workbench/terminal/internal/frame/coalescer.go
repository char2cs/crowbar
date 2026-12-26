package frame

const (
	maxCoalesceBytes = 256 * 1024
	frameBufferBytes = 64 * 1024
)

type Coalescer struct {
	frames  <-chan Output
	pending *Output
	buf     []byte
}

func NewCoalescer(
	frames <-chan Output,
) *Coalescer {
	return &Coalescer{frames: frames, buf: make([]byte, 0, frameBufferBytes)}
}

func (c *Coalescer) Next() (
	payload []byte,
	ok bool,
) {
	frame, ok := c.receive()
	if !ok {
		return nil, false
	}
	if frame.Snapshot {
		return c.start(TagSnapshot, frame.Data), true
	}
	c.start(TagOutput, frame.Data)
	c.drain()
	return c.buf, true
}

func (c *Coalescer) receive() (
	frame Output,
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

func (c *Coalescer) start(
	tag byte,
	data []byte,
) []byte {
	c.buf = append(append(c.buf[:0], tag), data...)
	return c.buf
}

func (c *Coalescer) drain() {
	for len(c.buf) < maxCoalesceBytes {
		if !c.absorbNext() {
			return
		}
	}
}

func (c *Coalescer) absorbNext() bool {
	select {
	case next, ok := <-c.frames:
		return ok && c.absorb(next)
	default:
		return false
	}
}

func (c *Coalescer) absorb(
	next Output,
) bool {
	if next.Snapshot {
		c.pending = &next
		return false
	}
	c.buf = append(c.buf, next.Data...)
	return true
}
