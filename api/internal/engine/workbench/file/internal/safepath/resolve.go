package safepath

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Resolve(
	root string,
	rel string,
) (
	full string,
	err error,
) {
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("%w: %q is absolute", ErrPathEscapesWorkspace, rel)
	}
	escapesRoot := rel != "" && !filepath.IsLocal(rel)
	if escapesRoot {
		return "", fmt.Errorf("%w: %q traverses outside the root", ErrPathEscapesWorkspace, rel)
	}
	full = filepath.Join(root, rel)
	if err := checkSymlinkContainment(root, full); err != nil {
		return "", err
	}
	return full, nil
}

func ResolveEntry(
	root string,
	rel string,
) (
	string,
	error,
) {
	clean := filepath.Clean(rel)
	namesEntry := filepath.IsLocal(clean) && clean != "."
	if rel == "" || !namesEntry {
		return "", fmt.Errorf("%w: %q names no entry under the root", ErrPathEscapesWorkspace, rel)
	}
	parent, err := Resolve(root, filepath.Dir(clean))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(clean)), nil
}

func checkSymlinkContainment(
	root string,
	full string,
) error {
	canonRoot, rootFound := evalSymlinks(root)
	ancestor := existingAncestor(full)
	if !rootFound || ancestor == "" {
		return nil
	}
	canonAncestor, ancestorFound := evalSymlinks(ancestor)
	if !ancestorFound || withinRoot(canonRoot, canonAncestor) {
		return nil
	}
	return fmt.Errorf("%w: %q resolves outside the root via a symlink", ErrPathEscapesWorkspace, full)
}

func evalSymlinks(
	path string,
) (
	canonical string,
	found bool,
) {
	canonical, err := filepath.EvalSymlinks(path)
	return canonical, err == nil
}

func existingAncestor(
	full string,
) string {
	p := filepath.Clean(full)
	for {
		if _, err := os.Lstat(p); err == nil {
			return p
		}
		parent := filepath.Dir(p)
		if parent == p {
			return ""
		}
		p = parent
	}
}

func withinRoot(
	root string,
	canonPath string,
) bool {
	rel, err := filepath.Rel(root, canonPath)
	if err != nil {
		return false
	}
	escapes := rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator))
	return !escapes
}
