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
	lines := lineCount(text)
	if maxLines <= 0 || lines <= maxLines {
		return Patch{Text: text, Lines: lines}
	}
	window := &patchWindow{maxLines: maxLines}
	for line := range strings.SplitAfterSeq(text, scan.LineFeed) {
		if window.truncated {
			break
		}
		window.accept(line)
	}
	window.flushHunk()
	return Patch{Text: window.text.String(), Lines: window.written, Truncated: window.truncated}
}

func lineCount(text string) int {
	lines := strings.Count(text, scan.LineFeed)
	if text == "" || strings.HasSuffix(text, scan.LineFeed) {
		return lines
	}
	return lines + 1
}

func (w *patchWindow) accept(line string) {
	if line == "" {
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
