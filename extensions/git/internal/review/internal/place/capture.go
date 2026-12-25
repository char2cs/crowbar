package place

import (
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
)

const (
	contextLines  = 3
	keptAtEachEnd = 20
	keptOfLine    = 200
	keptOfCutLine = 160
	hashMark      = "#"
	hashBase      = 16
)

func Lines(text string) []string {
	trimmed := strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if trimmed == "" {
		return nil
	}
	lines := strings.Split(trimmed, "\n")
	for i, line := range lines {
		lines[i] = clipped(line)
	}
	return lines
}

func clipped(line string) string {
	if len(line) <= keptOfLine {
		return line
	}
	whole := fnv.New64a()
	if _, err := whole.Write([]byte(line)); err != nil {
		return line
	}
	beginning := strings.ToValidUTF8(line[:keptOfCutLine], "")
	return beginning + hashMark + strconv.FormatUint(whole.Sum64(), hashBase)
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
