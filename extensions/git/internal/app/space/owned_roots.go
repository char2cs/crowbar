package space

import (
	"path/filepath"
	"slices"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type OwnedRoots struct {
	Space   Roots
	Folders *hostfolder.Port
}

func (r OwnedRoots) Roots(spaceID string) (
	roots []string,
	err error,
) {
	roots, err = r.Space.Roots(spaceID)
	if err != nil {
		return nil, err
	}
	listed, err := r.Folders.List(spaceID)
	if err != nil {
		return nil, err
	}
	spaceRoot := roots[0]
	for _, entry := range listed {
		roots = withWorktreeDir(roots, spaceRoot, entry.Spec)
	}
	return roots, nil
}

func withWorktreeDir(
	roots []string,
	spaceRoot string,
	spec spec.Spec,
) []string {
	owner, owned := folderowner.ParseKey(spec.Key)
	notWorktree := !owned || owner.Kind != folderowner.KindWorktree
	if notWorktree || spec.Path == nil {
		return roots
	}
	dir := filepath.Dir(*spec.Path)
	if folderowner.Inside(spaceRoot, dir) || slices.Contains(roots, dir) {
		return roots
	}
	return append(roots, dir)
}
