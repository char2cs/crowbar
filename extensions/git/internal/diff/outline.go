package diff

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

func (r *Reader) Outline(
	dir string,
	ref string,
) (
	files []FileOutline,
	err error,
) {
	if err = checkRef(ref); err != nil {
		return nil, err
	}
	tree, treeErr := readWorkingTree(r.git, dir)
	if treeErr != nil || tree.hasTracked() {
		return r.scan(cacheKey{dir: dir, ref: ref})
	}
	head, found := r.head(dir)
	if !found {
		return r.scan(cacheKey{dir: dir, ref: ref})
	}
	return r.cachedOutline(dir, ref, head)
}

func (r *Reader) RangeOutline(
	dir string,
	ref string,
) (
	files []FileOutline,
	err error,
) {
	if err = checkRef(ref); err != nil {
		return nil, err
	}
	return r.cachedOutline(dir, ref, "")
}

func (r *Reader) cachedOutline(
	dir string,
	ref string,
	head string,
) (
	files []FileOutline,
	err error,
) {
	files, err = r.outlines.get(cacheKey{dir: dir, ref: ref, head: head}, r.scan)
	return slices.Clone(files), err
}

func (r *Reader) scan(key cacheKey) (
	files []FileOutline,
	err error,
) {
	out, err := r.git.Run(key.dir, diffOp, renameFlag, contextFlag, key.ref, pathsFollow)
	if err != nil {
		return nil, fmt.Errorf("diff: outline: %w", err)
	}
	if err = cli.RequireSuccess("diff: review outline", out); err != nil {
		return nil, err
	}
	return scanOutline(out.Stdout), nil
}
