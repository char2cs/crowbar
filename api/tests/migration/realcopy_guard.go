package migration

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrProtectedStore = problem.New(problem.InvalidArgument, "realcopy: the source is, contains or lies inside the live Crowbar home or a provider home")

func RefuseProtected(
	source string,
) error {
	protected, err := protectedPaths()
	if err != nil {
		return err
	}
	resolvedSource, err := resolvePath(source)
	if err != nil {
		return err
	}
	for _, path := range protected {
		resolvedPath, err := resolvePath(path)
		if err != nil {
			return err
		}
		if overlaps(resolvedSource, resolvedPath) {
			return fmt.Errorf("realcopy: %s overlaps %s: %w", source, path, ErrProtectedStore)
		}
	}
	return nil
}

func resolvePath(
	path string,
) (
	resolved string,
	err error,
) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("realcopy: absolute %s: %w", path, err)
	}
	resolved, err = filepath.EvalSymlinks(absolute)
	if errors.Is(err, fs.ErrNotExist) {
		return absolute, nil
	}
	if err != nil {
		return "", fmt.Errorf("realcopy: resolve %s: %w", absolute, err)
	}
	return resolved, nil
}

func overlaps(
	left string,
	right string,
) bool {
	return within(left, right) || within(right, left)
}

func within(
	path string,
	dir string,
) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
