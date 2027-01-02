package hunk

import (
	"slices"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const maxBytes = 2 << 20

type Window struct {
	span  Span
	lines *output.Lines
	text  []byte
	read  int
	taken int
	cut   bool
	at    cursor
	open  copied
}

func NewWindow(span Span) (window *Window) {
	window = &Window{span: span}
	window.lines = output.NewLines(maxBytes+1, window.line)
	return window
}

func (w *Window) Write(data []byte) (
	taken int,
	err error,
) {
	return w.lines.Write(data)
}

func (w *Window) Started() bool {
	return w.read > 0
}

func (w *Window) Patch() (patch Patch) {
	if w.cut && w.at.inside() {
		w.closeCut()
	}
	text := w.text
	w.text = nil
	patch = Patch{Text: unsafe.String(unsafe.SliceData(text), len(text)), Lines: w.taken, Truncated: w.cut}
	if w.cut {
		patch.Next = w.span.Offset + w.taken
	}
	return patch
}

func (w *Window) line(line []byte) error {
	if len(line) > maxBytes {
		return output.ErrTooLarge
	}
	if w.read < w.span.Offset {
		w.pass(line)
		return nil
	}
	if w.full(line) {
		w.cut = true
		return output.ErrEnough
	}
	w.take(line)
	return nil
}

func (w *Window) pass(line []byte) {
	w.read++
	if w.at.inside() {
		w.at = w.at.past(line)
		return
	}
	if at, entered := enter(line); entered {
		w.at = at
	}
}

func (w *Window) full(line []byte) bool {
	if w.taken == 0 || completesTheLineAbove(line) {
		return false
	}
	return w.outOfLines() || len(w.text)+len(line) >= maxBytes
}

func (w *Window) outOfLines() bool {
	return w.span.MaxLines > 0 && w.taken >= w.span.MaxLines
}

func completesTheLineAbove(line []byte) bool {
	return len(line) > 0 && line[0] == scan.NoNewlineLine
}

func (w *Window) take(line []byte) {
	if w.taken == 0 && w.at.inside() {
		w.begin(w.at, w.at.rest())
	}
	within := w.at.inside()
	w.pass(line)
	if !within && w.at.inside() {
		w.begin(w.at, string(line)+scan.LineFeed)
		w.taken++
		return
	}
	w.open.changed = w.open.changed || changes(line)
	w.text = append(append(w.text, line...), scan.LineFeed...)
	w.taken++
}

func (w *Window) begin(
	from cursor,
	header string,
) {
	w.open = copied{from: from, above: w.taken, header: len(w.text)}
	w.text = append(w.text, header...)
	w.open.body = len(w.text)
}

func (w *Window) closeCut() {
	if !w.open.changed && w.open.above > 0 {
		w.text, w.taken = w.text[:w.open.header], w.open.above
		return
	}
	w.text = slices.Replace(w.text, w.open.header, w.open.body, []byte(w.open.from.until(w.at))...)
}
