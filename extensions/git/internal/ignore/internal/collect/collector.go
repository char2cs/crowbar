package collect

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/match"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

const (
	gitDir        = ".git"
	ignoreFile    = ".gitignore"
	excludeFile   = "info/exclude"
	nulFlag       = "-z"
	cachedFlag    = "--cached"
	pathsMark     = "--"
	ignoreFiles   = ":(glob)**/.gitignore"
	nulSeparator  = "\x00"
	commentMark   = "#"
	lineTrim      = "\r "
	keepGit       = "!/.git/"
	keepGitInside = "!/.git/**"
)

type collector struct {
	files    listing.Files
	root     string
	patterns []string
	covered  map[string]bool
}

func Collect(
	files listing.Files,
	runner Runner,
	checkout listing.Checkout,
) (
	patterns []string,
	err error,
) {
	c := &collector{files: files, root: checkout.Root}
	if checkout.Kind == listing.KindRepo {
		if err = c.read(filepath.Join(checkout.Root, gitDir, excludeFile), ""); err != nil {
			return nil, err
		}
	}
	if err = c.readListed(runner); err != nil {
		return nil, err
	}
	c.hide(checkout.IgnoredEntries)
	return append(c.patterns, keepGit, keepGitInside), nil
}

func (c *collector) readListed(runner Runner) error {
	out, err := runner.Run(c.root, lsFilesOp, nulFlag, cachedFlag, othersFlag, standardFlag, pathsMark, ignoreFiles)
	if err != nil {
		return fmt.Errorf("ignore: ls-files %s: %w", c.root, err)
	}
	for _, dir := range parentsFirst(out) {
		if dir != "" && c.ignored(dir) {
			continue
		}
		if err = c.read(filepath.Join(c.root, dir, ignoreFile), dir); err != nil {
			return err
		}
	}
	return nil
}

func parentsFirst(listed string) (dirs []string) {
	for name := range strings.SplitSeq(listed, nulSeparator) {
		if name == "" {
			continue
		}
		dir := path.Dir(name)
		if dir == "." {
			dir = ""
		}
		dirs = append(dirs, dir)
	}
	slices.SortFunc(dirs, bySegments)
	return slices.Compact(dirs)
}

func bySegments(
	a string,
	b string,
) int {
	return slices.Compare(strings.Split(a, match.RootMark), strings.Split(b, match.RootMark))
}

func (c *collector) ignored(dir string) bool {
	parent := path.Dir(dir)
	if parent != "." && c.ignored(parent) {
		return true
	}
	return match.Ignored(c.patterns, dir)
}

func (c *collector) hide(entries []string) {
	c.covered = map[string]bool{}
	var hidden []string
	for _, entry := range entries {
		dir := strings.TrimSuffix(entry, match.RootMark)
		if dir != entry && !c.settled(dir) {
			hidden = append(hidden, match.RootMark+match.Literal(dir)+match.RootMark)
		}
	}
	c.patterns = append(c.patterns, hidden...)
}

func (c *collector) settled(dir string) bool {
	if known, found := c.covered[dir]; found {
		return known
	}
	parent := path.Dir(dir)
	covered := parent != "." && c.settled(parent) || match.Ignored(c.patterns, dir)
	c.covered[dir] = covered
	return covered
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
		line = strings.TrimRight(line, lineTrim)
		if line != "" && !strings.HasPrefix(line, commentMark) {
			c.patterns = append(c.patterns, match.Anchor(rel, line))
		}
	}
	return nil
}
