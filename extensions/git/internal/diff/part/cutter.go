package part

import "slices"

const (
	mostRows    = 10_000
	mostBytes   = 1 << 20
	addedRow    = '+'
	removedRow  = '-'
	lineEndNote = '\\'
)

type Cutter struct {
	closed  []Part
	open    Part
	bytes   int
	oldLine int
	newLine int
	changed bool
	placed  bool
}

func (c *Cutter) Header() {
	c.open.Lines++
}

func (c *Cutter) Hunk(
	oldStart int,
	newStart int,
) {
	if c.isLong() {
		c.cut()
	}
	c.oldLine, c.newLine = oldStart, newStart
	c.place()
	c.open.Lines++
	c.changed = false
}

func (c *Cutter) Row(
	kind byte,
	size int,
) {
	if kind == lineEndNote {
		c.open.Lines++
		return
	}
	if c.changed && c.isLong() {
		c.cut()
		c.place()
	}
	c.open.Lines++
	c.bytes += size
	c.count(kind)
}

func (c *Cutter) Parts() []Part {
	if len(c.closed) == 0 {
		return nil
	}
	return append(slices.Clone(c.closed), c.open)
}

func (c *Cutter) count(kind byte) {
	switch kind {
	case addedRow:
		c.open.Added++
		c.newLine++
		c.changed = true
	case removedRow:
		c.open.Removed++
		c.oldLine++
		c.changed = true
	default:
		c.open.Context++
		c.oldLine++
		c.newLine++
	}
}

func (c *Cutter) isLong() bool {
	rows := c.open.Context + c.open.Added + c.open.Removed
	return rows >= mostRows || c.bytes >= mostBytes
}

func (c *Cutter) cut() {
	c.closed = append(c.closed, c.open)
	c.open = Part{Offset: c.open.Offset + c.open.Lines}
	c.bytes = 0
	c.changed, c.placed = false, false
}

func (c *Cutter) place() {
	if c.placed {
		return
	}
	c.open.OldStart, c.open.NewStart = c.oldLine, c.newLine
	c.placed = true
}
