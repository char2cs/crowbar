package app

import (
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type ownedRoots struct {
	spaceRoots
	folders *hostfolder.Port
}

func (r ownedRoots) Roots(spaceID string) (
	roots []string,
	err error,
) {
	roots, err = r.spaceRoots.Roots(spaceID)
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
	spec spec.Spec,
) []string {
	owner, owned := folder.ParseKey(spec.Key)
	notWorktree := !owned || owner.Kind != folder.KindWorktree
	if notWorktree || spec.Path == nil {
		return roots
	}
	dir := filepath.Dir(*spec.Path)
	if folder.Inside(spaceRoot, dir) || slices.Contains(roots, dir) {
		return roots
	}
	return append(roots, dir)
}
