package watching

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

const (
	anyDirs        = "/**/"
	patternComment = "#"
	patternNegate  = "!"
	patternSlash   = "/"
	patternTrim    = " \t\r"
)

func Patterns(
	root string,
	sources []ignore.Source,
) (
	lines []string,
) {
	for _, source := range sources {
		rel, ok := within(root, source.Base)
		if ok {
			lines = append(lines, rebase(rel, source.Lines)...)
		}
	}
	return lines
}

func within(
	root string,
	base string,
) (
	rel string,
	ok bool,
) {
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(base))
	escapes := rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
	if err != nil || escapes {
		return "", false
	}
	if rel == "." {
		return "", true
	}
	return filepath.ToSlash(rel), true
}

func rebase(
	rel string,
	lines []string,
) (
	out []string,
) {
	if rel == "" {
		return lines
	}
	for _, line := range lines {
		if moved, ok := move(rel, line); ok {
			out = append(out, moved)
		}
	}
	return out
}

func move(
	rel string,
	line string,
) (
	moved string,
	ok bool,
) {
	line = strings.TrimRight(line, patternTrim)
	if line == "" || strings.HasPrefix(line, patternComment) {
		return "", false
	}
	negate := ""
	if strings.HasPrefix(line, patternNegate) {
		negate = patternNegate
		line = line[1:]
	}
	body := strings.TrimSuffix(line, patternSlash)
	if body == "" {
		return "", false
	}
	dirMark := strings.TrimPrefix(line, body)
	return negate + anchor(rel, body) + dirMark, true
}

func anchor(
	rel string,
	body string,
) string {
	if strings.Contains(body, patternSlash) {
		return rel + patternSlash + strings.TrimPrefix(body, patternSlash)
	}
	return rel + anyDirs + body
}
