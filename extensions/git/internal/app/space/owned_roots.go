package space

import (
	"path/filepath"
	"slices"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"

	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type ownedRoots struct {
	space   Roots
	folders FolderLister
}

func NewOwnedRoots(
	space Roots,
	folders FolderLister,
) Roots {
	return ownedRoots{space: space, folders: folders}
}

func (r ownedRoots) Roots(spaceID string) (
	roots []string,
	err error,
) {
	roots, err = r.space.Roots(spaceID)
	if err != nil {
		return nil, err
	}
	listed, err := r.folders.List(spaceID)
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
	folderSpec spec.Spec,
) []string {
	if folderSpec.Path == nil {
		return roots
	}
	owner, owned := folderowner.ParsePlaced(folderSpec.Key, *folderSpec.Path)
	if !owned || owner.Kind != folderowner.KindWorktree {
		return roots
	}
	dir := filepath.Dir(*folderSpec.Path)
	if folderowner.Inside(spaceRoot, dir) || slices.Contains(roots, dir) {
		return roots
	}
	return append(roots, dir)
}
