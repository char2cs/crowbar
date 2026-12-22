package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	corehome "github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs/internal/place"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

const (
	sshDir      = ".ssh"
	gnupgDir    = ".gnupg"
	awsDir      = ".aws"
	configDir   = ".config"
	cliDir      = "gh"
	defaultFile = os.FileMode(0o644)
	defaultDir  = os.FileMode(0o755)
)

func New(
	home string,
) (
	reader Reader,
	writer Writer,
	remover Remover,
	err error,
) {
	canonical, err := filepath.EvalSymlinks(home)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("fs: resolve home: %w", err)
	}
	denied := []string{
		corehome.DefaultRootIn(canonical),
		filepath.Join(canonical, sshDir),
		filepath.Join(canonical, gnupgDir),
		filepath.Join(canonical, awsDir),
		filepath.Join(canonical, configDir, cliDir),
	}
	opened := &jail{home: canonical, denied: denied}
	return opened, opened, opened, nil
}

type jail struct {
	home   string
	denied []string
}

func (files *jail) resolve(
	scope tree.Scope,
	path string,
) (
	found place.Target,
	err error,
) {
	if !filepath.IsAbs(path) {
		return place.Target{}, fmt.Errorf("fs: resolve %q: %w", path, rejection.ErrPathNotAbsolute)
	}
	clean := filepath.Clean(path)
	miss := rejection.ErrPathOutsideRoots
	for _, root := range place.Candidates(scope) {
		canonical, evalErr := filepath.EvalSymlinks(root.Path)
		if evalErr != nil {
			continue
		}
		matched, rel := place.Match(root.Path, canonical, clean)
		if !matched {
			continue
		}
		if !root.Allocated && files.refuses(canonical) {
			miss = rejection.ErrRootRefused
			continue
		}
		if len(canonical) >= len(found.Root) {
			found = place.Target{Root: canonical, Rel: rel, Allocated: root.Allocated}
		}
	}
	return files.checked(found, miss, clean)
}

func (files *jail) checked(
	found place.Target,
	miss error,
	clean string,
) (
	checked place.Target,
	err error,
) {
	if found.Root == "" {
		return place.Target{}, fmt.Errorf("fs: resolve %q: %w", clean, miss)
	}
	if !found.Allocated && files.denies(filepath.Join(found.Root, found.Rel)) {
		return place.Target{}, fmt.Errorf("fs: resolve %q: %w", clean, rejection.ErrPathDenied)
	}
	return found, nil
}

func (files *jail) refuses(root string) (refused bool) {
	_, refused = place.Within(root, files.home)
	return refused
}

func (files *jail) denies(full string) (denied bool) {
	return slices.ContainsFunc(files.denied, func(dir string) bool {
		_, inside := place.Within(dir, full)
		return inside
	})
}

func (files *jail) open(
	found place.Target,
	operate func(root *os.Root) error,
) (
	err error,
) {
	root, err := os.OpenRoot(found.Root)
	if err != nil {
		return fmt.Errorf("fs: open root: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return operate(root)
}

func (files *jail) with(
	scope tree.Scope,
	path string,
	operate func(root *os.Root, rel string) error,
) (
	err error,
) {
	found, err := files.resolve(scope, path)
	if err != nil {
		return err
	}
	return files.open(found, func(root *os.Root) error {
		return operate(root, found.Rel)
	})
}
