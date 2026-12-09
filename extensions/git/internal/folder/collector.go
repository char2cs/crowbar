package folder

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

const (
	gitDir        = ".git"
	ignoreFile    = ".gitignore"
	excludeFile   = "info/exclude"
	commentMark   = "#"
	negationMark  = "!"
	anyDirs       = "**"
	anyDepth      = "/**/"
	gitKeep       = "!/.git/"
	gitKeepInside = "!/.git/**"
)

type collector struct {
	files    Files
	root     string
	patterns []string
}

func collectCheckout(
	files Files,
	root string,
) (
	patterns []string,
	err error,
) {
	c := &collector{files: files, root: root}
	return c.collect()
}

func collectRepo(
	files Files,
	root string,
) (
	patterns []string,
	err error,
) {
	c := &collector{files: files, root: root}
	if err = c.read(filepath.Join(root, gitDir, excludeFile), ""); err != nil {
		return nil, err
	}
	return c.collect()
}

func (c *collector) collect() (
	patterns []string,
	err error,
) {
	if err = c.walk(""); err != nil {
		return nil, err
	}
	return append(c.patterns, gitKeep, gitKeepInside), nil
}

func (c *collector) walk(rel string) error {
	entries, err := c.files.ReadDir(filepath.Join(c.root, rel))
	if err != nil {
		return err
	}
	if err = c.readIgnoreFile(rel, entries); err != nil {
		return err
	}
	for _, entry := range entries {
		if err = c.descend(rel, entry); err != nil {
			return err
		}
	}
	return nil
}

func (c *collector) readIgnoreFile(
	rel string,
	entries []Entry,
) error {
	for _, entry := range entries {
		if entry.Name == ignoreFile && !entry.Dir {
			return c.read(filepath.Join(c.root, rel, ignoreFile), rel)
		}
	}
	return nil
}

func (c *collector) descend(
	rel string,
	entry Entry,
) error {
	child := path.Join(rel, entry.Name)
	skipped := entry.Name == gitDir || c.ignored(child)
	if !entry.Dir || skipped {
		return nil
	}
	return c.walk(child)
}

func (c *collector) read(
	file string,
	rel string,
) error {
	content, err := c.files.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(string(content), "\n") {
		line = strings.TrimRight(line, "\r ")
		if isPattern(line) {
			c.patterns = append(c.patterns, anchor(rel, line))
		}
	}
	return nil
}

func isPattern(line string) bool {
	return line != "" && !strings.HasPrefix(line, commentMark)
}

func (c *collector) ignored(rel string) bool {
	ignored := false
	for _, pattern := range c.patterns {
		negated := strings.HasPrefix(pattern, negationMark)
		if matchesDir(strings.TrimPrefix(pattern, negationMark), rel) {
			ignored = !negated
		}
	}
	return ignored
}

func matchesDir(
	pattern string,
	rel string,
) bool {
	pattern = strings.TrimSuffix(pattern, "/")
	if strings.HasPrefix(pattern, "/") || strings.Contains(pattern, "/") {
		return matchSegments(
			strings.Split(strings.TrimPrefix(pattern, "/"), "/"),
			strings.Split(rel, "/"),
		)
	}
	matched, err := path.Match(pattern, path.Base(rel))
	return err == nil && matched
}

func matchSegments(
	pattern []string,
	segments []string,
) bool {
	if len(pattern) == 0 {
		return len(segments) == 0
	}
	if pattern[0] != anyDirs {
		matched, err := path.Match(pattern[0], first(segments))
		return len(segments) > 0 && err == nil && matched &&
			matchSegments(pattern[1:], segments[1:])
	}
	if len(pattern) == 1 {
		return len(segments) > 0
	}
	for skip := range len(segments) + 1 {
		if matchSegments(pattern[1:], segments[skip:]) {
			return true
		}
	}
	return false
}

func first(segments []string) string {
	if len(segments) == 0 {
		return ""
	}
	return segments[0]
}

func anchor(
	rel string,
	line string,
) string {
	if rel == "" {
		return line
	}
	negation := ""
	if strings.HasPrefix(line, negationMark) {
		negation = negationMark
		line = strings.TrimPrefix(line, negationMark)
	}
	rooted := strings.HasPrefix(line, "/") || isRooted(line)
	line = strings.TrimPrefix(line, "/")
	if rooted {
		return negation + "/" + rel + "/" + line
	}
	return negation + "/" + rel + anyDepth + line
}

func isRooted(line string) bool {
	return strings.Contains(strings.TrimSuffix(line, "/"), "/")
}
