package collect

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/match"
)

const (
	gitDir        = ".git"
	ignoreFile    = ".gitignore"
	excludeFile   = "info/exclude"
	commentMark   = "#"
	lineTrim      = "\r "
	keepGit       = "!/.git/"
	keepGitInside = "!/.git/**"
)

type collector struct {
	Files    listing.Files
	root     string
	Patterns []string
}

func Collect(
	files listing.Files,
	checkout listing.Checkout,
) (
	patterns []string,
	err error,
) {
	c := &collector{Files: files, root: checkout.Root}
	if checkout.Kind == listing.KindRepo {
		if err = c.read(filepath.Join(checkout.Root, gitDir, excludeFile), ""); err != nil {
			return nil, err
		}
	}
	if err = c.walk(""); err != nil {
		return nil, err
	}
	return append(c.Patterns, keepGit, keepGitInside), nil
}

func (c *collector) walk(rel string) error {
	entries, err := c.Files.ReadDir(filepath.Join(c.root, rel))
	if err != nil {
		return err
	}
	if hasIgnoreFile(entries) {
		if err = c.read(filepath.Join(c.root, rel, ignoreFile), rel); err != nil {
			return err
		}
	}
	for _, entry := range entries {
		if err = c.descend(rel, entry); err != nil {
			return err
		}
	}
	return nil
}

func hasIgnoreFile(entries []listing.Entry) bool {
	for _, entry := range entries {
		if entry.Name == ignoreFile && !entry.Dir {
			return true
		}
	}
	return false
}

func (c *collector) descend(
	rel string,
	entry listing.Entry,
) error {
	child := path.Join(rel, entry.Name)
	skipped := entry.Name == gitDir || match.Ignored(c.Patterns, child)
	if !entry.Dir || skipped {
		return nil
	}
	return c.walk(child)
}

func (c *collector) read(
	file string,
	rel string,
) error {
	content, err := c.Files.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(string(content), "\n") {
		line = strings.TrimRight(line, lineTrim)
		if line != "" && !strings.HasPrefix(line, commentMark) {
			c.Patterns = append(c.Patterns, match.Anchor(rel, line))
		}
	}
	return nil
}
