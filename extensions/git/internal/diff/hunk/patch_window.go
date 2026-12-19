package hunk

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const hunkMarker = "@@"

type patchWindow struct {
	text      strings.Builder
	maxLines  int
	written   int
	hunk      []string
	truncated bool
}

func WindowOf(
	text string,
	maxLines int,
) Patch {
	window := &patchWindow{maxLines: maxLines}
	for _, line := range strings.SplitAfter(text, scan.LineFeed) {
		if window.truncated {
			break
		}
		window.accept(line)
	}
	window.flushHunk()
	return Patch{Text: window.text.String(), Lines: window.written, Truncated: window.truncated}
}

func (w *patchWindow) accept(line string) {
	if line == "" {
		return
	}
	if w.maxLines <= 0 {
		w.write(line)
		return
	}
	if strings.HasPrefix(line, hunkMarker) {
		w.flushHunk()
		w.buffer(line)
		return
	}
	if len(w.hunk) > 0 && !strings.HasPrefix(line, scan.DiffGitPrefix) {
		w.buffer(line)
		return
	}
	w.flushHunk()
	w.write(line)
}

func (w *patchWindow) buffer(line string) {
	w.hunk = append(w.hunk, line)
	if w.written+len(w.hunk) <= w.maxLines {
		return
	}
	w.hunk = cutHunk(w.hunk, w.maxLines-w.written)
	w.flushHunk()
	w.truncated = true
}

func (w *patchWindow) flushHunk() {
	lines := w.hunk
	w.hunk = nil
	for _, line := range lines {
		w.write(line)
	}
}

func (w *patchWindow) write(line string) {
	w.text.WriteString(line)
	w.written++
}
