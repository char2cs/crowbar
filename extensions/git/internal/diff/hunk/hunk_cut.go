package hunk

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const (
	minCutRoom      = 2
	cutHeaderFormat = "@@ -%d,%d +%d,%d @@%s\n"
	lineEnding      = "\r\n"
)

func cutHunk(
	hunk string,
	room int,
) cutResult {
	if room < minCutRoom {
		return cutResult{}
	}
	first, rest := headLines(hunk, 1)
	header, isHeader := strings.CutPrefix(strings.TrimRight(first, lineEnding), scan.HunkPrefix)
	shape, parsed := scan.ParseHunkShape(header)
	if !isHeader || !parsed {
		return cutResult{}
	}
	body, _ := headLines(rest, room-1)
	oldCount, newCount, changes := countCut(body)
	if changes == 0 {
		return cutResult{}
	}
	_, tail, _ := strings.Cut(header, scan.HunkEndMarker)
	return cutResult{
		header: fmt.Sprintf(cutHeaderFormat, shape.OldStart, oldCount, shape.NewStart, newCount, tail),
		body:   body,
		lines:  room,
	}
}

func headLines(
	text string,
	count int,
) (
	head string,
	rest string,
) {
	end := 0
	for line := range strings.SplitAfterSeq(text, scan.LineFeed) {
		if count == 0 {
			break
		}
		end += len(line)
		count--
	}
	return text[:end], text[end:]
}

func countCut(body string) (
	oldCount int,
	newCount int,
	changes int,
) {
	for line := range strings.SplitSeq(strings.TrimSuffix(body, scan.LineFeed), scan.LineFeed) {
		oldLines, newLines, changed := lineWeight(line)
		oldCount += oldLines
		newCount += newLines
		changes += changed
	}
	return oldCount, newCount, changes
}

func lineWeight(line string) (
	oldLines int,
	newLines int,
	changes int,
) {
	if line == "" {
		return 1, 1, 0
	}
	switch line[0] {
	case scan.AddedLine:
		return 0, 1, 1
	case scan.RemovedLine:
		return 1, 0, 1
	case scan.NoNewlineLine:
		return 0, 0, 0
	}
	return 1, 1, 0
}
