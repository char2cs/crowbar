package collect

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/match"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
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
	c := &collector{files: files, root: checkout.Root, covered: map[string]bool{}}
	if checkout.Kind == listing.KindRepo {
		if err = c.readExclude(runner); err != nil {
			return nil, err
		}
	}
	if err = c.readListed(runner, checkout.UntrackedEntries, checkout.IgnoredEntries); err != nil {
		return nil, err
	}
	if err = c.readIgnored(checkout.IgnoredEntries); err != nil {
		return nil, err
	}
	return append(c.patterns, keepGit, keepGitInside), nil
}

func (c *collector) readExclude(runner Runner) error {
	usual := filepath.Join(gitDir, excludeFile)
	err := c.read(filepath.Join(c.root, usual), "")
	if err == nil {
		return nil
	}
	output, runErr := runner.Run(c.root, "rev-parse", "--git-path", excludeFile)
	held := strings.TrimSpace(output)
	if runErr != nil || held == usual {
		return errors.Join(err, runErr)
	}
	return c.readElsewhere(held)
}

func (c *collector) readElsewhere(held string) error {
	if !filepath.IsAbs(held) {
		held = filepath.Join(c.root, held)
	}
	err := c.read(held, "")
	var denied problem.Error
	if errors.As(err, &denied) && denied.Kind == problem.KindRefused {
		return nil
	}
	return err
}

func (c *collector) readListed(
	runner Runner,
	untracked []string,
	ignored []string,
) error {
	dirs, err := c.ignoreDirs(runner, untracked, ignored)
	if err != nil {
		return err
	}
	for _, dir := range dirs {
		if dir != "" && c.ignored(dir) {
			continue
		}
		if err = c.read(filepath.Join(c.root, dir, ignoreFile), dir); err != nil {
			return err
		}
	}
	return nil
}

func (c *collector) ignored(dir string) bool {
	parent := path.Dir(dir)
	if parent != "." && c.ignored(parent) {
		return true
	}
	return match.Ignored(c.patterns, dir)
}

func (c *collector) readIgnored(entries []string) error {
	for _, entry := range entries {
		dir := strings.TrimSuffix(entry, match.RootMark)
		if dir == entry || c.settled(dir) {
			continue
		}
		if err := c.read(filepath.Join(c.root, dir, ignoreFile), dir); err != nil {
			return err
		}
	}
	return nil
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
