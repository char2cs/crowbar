package hunk

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const hunkMarker = "@@"

func WindowOf(
	text string,
	maxLines int,
) Patch {
	lines := lineCount(text)
	if maxLines <= 0 || lines <= maxLines {
		return Patch{Text: text, Lines: lines}
	}
	return cutAt(text, maxLines)
}

func cutAt(
	text string,
	maxLines int,
) Patch {
	start, above, offset, read := 0, 0, 0, 0
	open := false
	for line := range strings.SplitAfterSeq(text, scan.LineFeed) {
		switch {
		case strings.HasPrefix(line, hunkMarker):
			start, above, open = offset, read, true
		case strings.HasPrefix(line, scan.DiffGitPrefix):
			open = false
		}
		offset += len(line)
		read++
		if open && read > maxLines {
			return joined(text[:start], above, cutHunk(text[start:offset], maxLines-above))
		}
	}
	return Patch{Text: text, Lines: lineCount(text)}
}

func joined(
	kept string,
	above int,
	cut cutResult,
) Patch {
	var out strings.Builder
	out.Grow(len(kept) + len(cut.header) + len(cut.body))
	out.WriteString(kept)
	out.WriteString(cut.header)
	out.WriteString(cut.body)
	return Patch{Text: out.String(), Lines: above + cut.lines, Truncated: true}
}

func lineCount(text string) int {
	lines := strings.Count(text, scan.LineFeed)
	if text == "" || strings.HasSuffix(text, scan.LineFeed) {
		return lines
	}
	return lines + 1
}
