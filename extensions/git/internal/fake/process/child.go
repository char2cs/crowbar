package process

import "bytes"

type Child struct {
	chunks []Chunk
	next   int
	exit   int32
	killed bool
}

func NewChild(
	chunks []Chunk,
	exit int32,
) *Child {
	return &Child{chunks: chunks, exit: exit}
}

func (c *Child) Read() (
	chunk Chunk,
	found bool,
	err error,
) {
	if c.killed || c.next >= len(c.chunks) {
		return Chunk{}, false, nil
	}
	chunk = c.chunks[c.next]
	c.next++
	return chunk, true, nil
}

func (c *Child) Wait() (
	exit int32,
	err error,
) {
	return c.exit, nil
}

func (c *Child) Kill() {
	c.killed = true
}

func (c *Child) Killed() bool {
	return c.killed
}

func (c *Child) Output() (
	stdout []byte,
	stderr []byte,
) {
	var out, errs bytes.Buffer
	for _, chunk := range c.chunks {
		stream := &out
		if chunk.Stderr {
			stream = &errs
		}
		stream.Write(chunk.Data)
	}
	return out.Bytes(), errs.Bytes()
}
