package tooldiff

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
)

func patchDiff(
	path string,
	cwd string,
	hunks []tool.PatchHunk,
) string {
	path = diffName(path, cwd)
	if path == "" || len(hunks) == 0 {
		return ""
	}
	var out strings.Builder
	fmt.Fprintf(&out, "--- a/%s\n+++ b/%s\n", path, path)
	for _, hunk := range hunks {
		oldCount, newCount := hunkCounts(hunk)
		fmt.Fprintf(&out, "@@ -%s +%s @@\n", hunkRange(hunk.OldStart, oldCount), hunkRange(hunk.NewStart, newCount))
		for _, line := range hunk.Lines {
			out.WriteString(line + "\n")
		}
	}
	return out.String()
}

func hunkCounts(
	hunk tool.PatchHunk,
) (
	oldCount int,
	newCount int,
) {
	for _, line := range hunk.Lines {
		switch {
		case strings.HasPrefix(line, "-"):
			oldCount++
		case strings.HasPrefix(line, "+"):
			newCount++
		default:
			oldCount++
			newCount++
		}
	}
	return oldCount, newCount
}
