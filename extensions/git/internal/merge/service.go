package merge

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Service struct {
	git    Git
	files  Files
	logger Logger
}

func New(
	git Git,
	files Files,
	logger Logger,
) *Service {
	return &Service{git: git, files: files, logger: logger}
}

func (m *Service) run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = m.git.Run(dir, args...)
	if err != nil {
		return cli.Result{}, fmt.Errorf("merge: %s: %w", args[0], err)
	}
	return result, nil
}

func (m *Service) require(
	op string,
	dir string,
	args ...string,
) error {
	result, err := m.run(dir, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess(op, result)
}

func (m *Service) exists(path string) bool {
	_, err := m.files.Stat(path)
	return err == nil
}

func (m *Service) gitDir(dir string) string {
	result, err := m.run(dir, "rev-parse", "--git-dir")
	if err != nil || result.ExitCode != 0 {
		return filepath.Join(dir, ".git")
	}
	path := strings.TrimSpace(result.Stdout)
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}
