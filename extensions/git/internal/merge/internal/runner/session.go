package runner

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
)

const textLimit = 1 << 16

type session struct {
	git   dep.Git
	files dep.Files
}

func New(
	git dep.Git,
	files dep.Files,
) Runner {
	return &session{git: git, files: files}
}

func (m *session) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = m.git.Run(dir, args...)
	return result, failed(args[0], err)
}

func (m *session) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = m.git.Stream(dir, out, args...)
	return result, failed(args[0], err)
}

func (m *session) Feed(
	dir string,
	input []byte,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = m.git.Feed(dir, input, args...)
	return result, failed(args[0], err)
}

func failed(
	op string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("merge: %s: %w", op, err)
}

func (m *session) Require(
	op string,
	dir string,
	args ...string,
) error {
	result, err := m.Run(dir, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess(op, result)
}

func (m *session) Exists(path string) bool {
	_, err := m.files.Stat(path)
	return err == nil
}

func (m *session) Text(path string) (
	content string,
	err error,
) {
	data, err := m.files.Read(path, 0, textLimit)
	if err != nil {
		return "", fmt.Errorf("merge: read %s: %w", path, err)
	}
	return string(data), nil
}

func (m *session) Found(path string) (
	found bool,
	err error,
) {
	_, err = m.files.Stat(path)
	if err == nil {
		return true, nil
	}
	if problem.IsMissing(err) {
		return false, nil
	}
	return false, fmt.Errorf("merge: stat %s: %w", path, err)
}

func (m *session) GitDir(dir string) string {
	result, err := m.Run(dir, "rev-parse", "--git-dir")
	if err != nil || result.ExitCode != 0 {
		return filepath.Join(dir, ".git")
	}
	path := strings.TrimSpace(result.Stdout)
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}
