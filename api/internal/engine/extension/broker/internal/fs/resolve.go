package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (files *Files) resolve(
	scope brokermodel.Scope,
	path string,
) (
	found target,
	err error,
) {
	if !filepath.IsAbs(path) {
		return target{}, fmt.Errorf("fs: resolve %q: %w", path, model.ErrPathNotAbsolute)
	}
	clean := filepath.Clean(path)
	miss := model.ErrPathOutsideRoots
	for _, root := range candidates(scope) {
		canonical, evalErr := filepath.EvalSymlinks(root.path)
		if evalErr != nil {
			continue
		}
		matched, rel := match(root.path, canonical, clean)
		if !matched {
			continue
		}
		if !root.allocated && files.refuses(canonical) {
			miss = model.ErrRootRefused
			continue
		}
		if len(canonical) >= len(found.root) {
			found = target{root: canonical, rel: rel, allocated: root.allocated}
		}
	}
	return files.checked(found, miss, clean)
}

func (files *Files) checked(
	found target,
	miss error,
	clean string,
) (
	checked target,
	err error,
) {
	if found.root == "" {
		return target{}, fmt.Errorf("fs: resolve %q: %w", clean, miss)
	}
	if !found.allocated && files.denies(filepath.Join(found.root, found.rel)) {
		return target{}, fmt.Errorf("fs: resolve %q: %w", clean, model.ErrPathDenied)
	}
	return found, nil
}

func (files *Files) refuses(root string) (refused bool) {
	_, refused = within(root, files.home)
	return refused
}

func (files *Files) denies(full string) (denied bool) {
	return slices.ContainsFunc(files.denied, func(dir string) bool {
		_, inside := within(dir, full)
		return inside
	})
}

func candidates(
	scope brokermodel.Scope,
) (
	roots []candidate,
) {
	for _, path := range scope.Allocated {
		roots = append(roots, candidate{path: path, allocated: true})
	}
	if scope.Space != "" {
		roots = append(roots, candidate{path: scope.Space})
	}
	return roots
}

func match(
	spelled string,
	canonical string,
	clean string,
) (
	matched bool,
	rel string,
) {
	if rel, matched = within(canonical, clean); matched {
		return true, rel
	}
	rel, matched = within(filepath.Clean(spelled), clean)
	return matched, rel
}

func within(
	root string,
	path string,
) (
	rel string,
	inside bool,
) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return "", false
	}
	return rel, filepath.IsLocal(rel)
}

func (files *Files) open(
	found target,
	operate func(root *os.Root) error,
) (
	err error,
) {
	root, err := os.OpenRoot(found.root)
	if err != nil {
		return fmt.Errorf("fs: open root: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return operate(root)
}

func (files *Files) with(
	scope brokermodel.Scope,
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
		return operate(root, found.rel)
	})
}

type candidate struct {
	path      string
	allocated bool
}

type target struct {
	root      string
	rel       string
	allocated bool
}
