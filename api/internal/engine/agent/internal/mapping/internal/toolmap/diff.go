package toolmap

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	gitDiffPrefix     = "diff --git "
	unifiedDiffPrefix = "--- "
)

func buildDiffFiles(
	files *descriptor.DiffFilesSpec,
	decoded map[string]any,
) string {
	if files == nil {
		return ""
	}
	var out strings.Builder
	for _, row := range mapvalue.Objects(decoded, descriptor.Paths(files.Items)) {
		path := strings.TrimLeft(mapfield.String(row, descriptor.Paths(files.Path)), "/")
		diff := mapfield.String(row, descriptor.Paths(files.Diff))
		if path == "" || diff == "" {
			continue
		}
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
		writeDiffFile(&out, files, row, path, diff)
	}
	return out.String()
}

func writeDiffFile(
	out *strings.Builder,
	files *descriptor.DiffFilesSpec,
	row map[string]any,
	path string,
	diff string,
) {
	switch whole := wholeFileKind(files, row); whole {
	case "":
		writeUnifiedDiff(out, path, diff)
	case descriptor.DiffAdded:
		writeAddedFile(out, path, diff)
	default:
		writeDeletedFile(out, path, diff)
	}
}

func writeUnifiedDiff(
	out *strings.Builder,
	path string,
	diff string,
) {
	if !hasDiffHeader(diff) {
		fmt.Fprintf(out, "--- a/%s\n+++ b/%s\n", path, path)
	}
	out.WriteString(diff)
	if !strings.HasSuffix(diff, "\n") {
		out.WriteByte('\n')
	}
}

func hasDiffHeader(diff string) bool {
	return strings.HasPrefix(diff, gitDiffPrefix) || strings.HasPrefix(diff, unifiedDiffPrefix)
}

func wholeFileKind(
	files *descriptor.DiffFilesSpec,
	row map[string]any,
) string {
	if files.Kind == "" {
		return ""
	}
	return files.Whole[mapfield.String(row, descriptor.Paths(files.Kind))]
}

func writeAddedFile(
	out *strings.Builder,
	path string,
	content string,
) {
	lines := wholeFileLines(content)
	fmt.Fprintf(out, "--- /dev/null\n+++ b/%s\n@@ -0,0 +1%s @@\n", path, hunkCount(len(lines)))
	writeSignedLines(out, "+", lines)
}

func writeDeletedFile(
	out *strings.Builder,
	path string,
	content string,
) {
	lines := wholeFileLines(content)
	fmt.Fprintf(out, "--- a/%s\n+++ /dev/null\n@@ -1%s +0,0 @@\n", path, hunkCount(len(lines)))
	writeSignedLines(out, "-", lines)
}

func wholeFileLines(content string) []string {
	return strings.Split(strings.TrimSuffix(content, "\n"), "\n")
}

func writeSignedLines(
	out *strings.Builder,
	sign string,
	lines []string,
) {
	for _, line := range lines {
		out.WriteString(sign + line + "\n")
	}
}

func hunkCount(lines int) string {
	if lines == 1 {
		return ""
	}
	return fmt.Sprintf(",%d", lines)
}
