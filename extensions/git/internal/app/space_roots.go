package app

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type spaceRoots struct {
	spaces  *space.Port
	folders *hostfolder.Port
}

func (r spaceRoots) Roots(spaceID string) (
	roots []string,
	err error,
) {
	found, err := r.spaces.Get(spaceID)
	if err != nil {
		return nil, err
	}
	owned, err := r.folders.List(spaceID)
	if err != nil {
		return nil, err
	}
	roots = []string{found.Root}
	for _, entry := range owned {
		roots = withWorktreeDir(roots, found.Root, entry.Spec)
	}
	return roots, nil
}

func withWorktreeDir(
	roots []string,
	spaceRoot string,
	spec hostfolder.Spec,
) []string {
	owner, owned := folder.ParseKey(spec.Key)
	if !owned || owner.Kind != folder.KindWorktree || spec.Path == nil {
		return roots
	}
	dir := filepath.Dir(*spec.Path)
	if strings.HasPrefix(dir+"/", filepath.Clean(spaceRoot)+"/") || slices.Contains(roots, dir) {
		return roots
	}
	return append(roots, dir)
}
