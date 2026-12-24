package place

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

const (
	contextLines  = 3
	keptAtEachEnd = 20
)

func Lines(text string) []string {
	trimmed := strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func Capture(
	lines []string,
	start int,
	end int,
) (
	found *discussion.Anchor,
) {
	first, last := start-1, min(end, len(lines))
	if first < 0 || first >= last {
		return nil
	}
	found = &discussion.Anchor{
		Before: slices.Clone(lines[max(0, first-contextLines):first]),
		Lines:  slices.Clone(lines[first:last]),
		After:  slices.Clone(lines[last:min(len(lines), last+contextLines)]),
	}
	found.Omitted = max(0, len(found.Lines)-2*keptAtEachEnd)
	if found.Omitted > 0 {
		found.Lines = slices.Delete(found.Lines, keptAtEachEnd, keptAtEachEnd+found.Omitted)
	}
	return found
}
