package toolmap

import (
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const noNewlineMarker = '\\'

func buildPatch(
	patch *descriptor.PatchSpec,
	decoded map[string]any,
) (hunks []tool.PatchHunk) {
	if patch == nil {
		return nil
	}
	if patch.Unified != "" {
		return unifiedHunks(mapfield.String(decoded, descriptor.Paths(patch.Unified)))
	}
	for _, row := range mapvalue.Objects(decoded, descriptor.Paths(patch.Items)) {
		lines := mapvalue.Strings(row, descriptor.Paths(patch.Lines))
		if len(lines) == 0 {
			continue
		}
		oldStart, _ := mapvalue.Int(row, descriptor.Paths(patch.OldStart))
		newStart, _ := mapvalue.Int(row, descriptor.Paths(patch.NewStart))
		hunks = append(hunks, tool.PatchHunk{OldStart: oldStart, NewStart: newStart, Lines: lines})
	}
	return hunks
}

func unifiedHunks(diff string) (hunks []tool.PatchHunk) {
	for _, line := range strings.Split(diff, "\n") {
		if hunk, isHeader := parseHunkHeader(line); isHeader {
			hunks = appendHunk(hunks, hunk)
			continue
		}
		outsideHunk := len(hunks) == 0 || line == ""
		if outsideHunk || line[0] == noNewlineMarker {
			continue
		}
		last := &hunks[len(hunks)-1]
		last.Lines = append(last.Lines, line)
	}
	return hunks
}

func appendHunk(
	hunks []tool.PatchHunk,
	hunk *tool.PatchHunk,
) []tool.PatchHunk {
	if hunk == nil {
		return hunks
	}
	return append(hunks, *hunk)
}

func parseHunkHeader(line string) (
	hunk *tool.PatchHunk,
	isHeader bool,
) {
	oldRange, newRange, isHeader := hunkRanges(line)
	if !isHeader {
		return nil, false
	}
	oldStart, oldErr := rangeStart(oldRange)
	newStart, newErr := rangeStart(newRange)
	if oldErr != nil || newErr != nil {
		return nil, true
	}
	return &tool.PatchHunk{OldStart: oldStart, NewStart: newStart}, true
}

func hunkRanges(line string) (
	oldRange string,
	newRange string,
	wellFormed bool,
) {
	rest, ok := strings.CutPrefix(line, "@@ -")
	if !ok {
		return "", "", false
	}
	oldRange, rest, ok = strings.Cut(rest, " +")
	if !ok {
		return "", "", false
	}
	newRange, _, ok = strings.Cut(rest, " @@")
	return oldRange, newRange, ok && isRange(oldRange) && isRange(newRange)
}

func isRange(text string) bool {
	start, count, hasCount := strings.Cut(text, ",")
	return isDigits(start) && (!hasCount || isDigits(count))
}

func isDigits(text string) bool {
	notDigit := func(r rune) bool { return r < '0' || r > '9' }
	return text != "" && !strings.ContainsFunc(text, notDigit)
}

func rangeStart(text string) (
	start int,
	err error,
) {
	digits, _, _ := strings.Cut(text, ",")
	return strconv.Atoi(digits)
}
