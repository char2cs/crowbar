package save

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	nul             = "\x00"
	folderEnd       = "/"
	literalPathspec = ":(top,literal)"
)

func (m saver) Stage(
	dir string,
	chosen []string,
	leaving []string,
) error {
	if err := m.add(dir, chosen); err != nil {
		return err
	}
	return m.unstage(dir, leaving)
}

func (m saver) add(
	dir string,
	paths []string,
) error {
	if len(paths) == 0 {
		return nil
	}
	var names strings.Builder
	for _, path := range paths {
		names.WriteString(strings.TrimSuffix(path, folderEnd) + nul)
	}
	return m.feed("stage files", dir, names.String(), "update-index", "--add", "--remove", "--replace", "-z", "--stdin")
}

func (m saver) unstage(
	dir string,
	paths []string,
) error {
	if len(paths) == 0 {
		return nil
	}
	specs := literalPathspec + strings.Join(paths, nul+literalPathspec)
	return m.feed("unstage files", dir, specs, "restore", "--staged", "--pathspec-from-file=-", "--pathspec-file-nul")
}

func (m saver) feed(
	op string,
	dir string,
	input string,
	args ...string,
) error {
	result, err := m.session.Feed(dir, []byte(input), args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess(op, result)
}
