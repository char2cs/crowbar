package transcript

import (
	"fmt"
	"strings"
)

const diffContextLines = 3

func editDiff(
	path string,
	cwd string,
	before string,
	after string,
) string {
	if path == "" || before == after {
		return ""
	}
	path = diffName(path, cwd)
	oldLines, newLines := splitLines(before), splitLines(after)
	prefix := commonPrefix(oldLines, newLines)
	suffix := commonSuffix(oldLines, newLines, prefix)
	lead, trail := min(prefix, diffContextLines), min(suffix, diffContextLines)
	oldEnd, newEnd := len(oldLines)-suffix, len(newLines)-suffix
	oldCount := lead + oldEnd - prefix + trail
	newCount := lead + newEnd - prefix + trail
	from := "a/" + path
	if before == "" {
		from = "/dev/null"
	}
	body := editBody(oldLines, newLines, prefix, lead, trail, oldEnd, newEnd)
	return fmt.Sprintf("--- %s\n+++ b/%s\n@@ -%s +%s @@\n%s",
		from, path, hunkRange(prefix-lead+1, oldCount), hunkRange(prefix-lead+1, newCount), body)
}

func editBody(
	oldLines []string,
	newLines []string,
	prefix int,
	lead int,
	trail int,
	oldEnd int,
	newEnd int,
) string {
	var body strings.Builder
	for _, line := range oldLines[prefix-lead : prefix] {
		body.WriteString(" " + line + "\n")
	}
	for _, line := range oldLines[prefix:oldEnd] {
		body.WriteString("-" + line + "\n")
	}
	for _, line := range newLines[prefix:newEnd] {
		body.WriteString("+" + line + "\n")
	}
	for _, line := range oldLines[oldEnd : oldEnd+trail] {
		body.WriteString(" " + line + "\n")
	}
	return body.String()
}

func commonPrefix(
	oldLines []string,
	newLines []string,
) (
	prefix int,
) {
	shortest := min(len(oldLines), len(newLines))
	for prefix < shortest && oldLines[prefix] == newLines[prefix] {
		prefix++
	}
	return prefix
}

func commonSuffix(
	oldLines []string,
	newLines []string,
	prefix int,
) (
	suffix int,
) {
	room := min(len(oldLines), len(newLines)) - prefix
	for suffix < room && oldLines[len(oldLines)-1-suffix] == newLines[len(newLines)-1-suffix] {
		suffix++
	}
	return suffix
}

func hunkRange(
	start int,
	count int,
) string {
	if count == 0 {
		start--
	}
	return fmt.Sprintf("%d,%d", start, count)
}

func splitLines(
	text string,
) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
