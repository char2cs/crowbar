package diff

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	diffcache "github.com/char2cs/crowbar/extensions/git/internal/diff/cache"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
)

func (r *Reader) Outline(
	dir string,
	ref string,
) (
	files []scan.FileOutline,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return nil, err
	}
	tree, treeErr := tree.ReadWorkingTree(r.git, dir)
	if treeErr != nil || tree.HasTracked() {
		return r.scan(diffcache.CacheKey{Dir: dir, Ref: ref})
	}
	head, found := r.Head(dir)
	if !found {
		return r.scan(diffcache.CacheKey{Dir: dir, Ref: ref})
	}
	return r.cachedOutline(dir, ref, head)
}

func (r *Reader) RangeOutline(
	dir string,
	ref string,
) (
	files []scan.FileOutline,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return nil, err
	}
	return r.cachedOutline(dir, ref, "")
}

func (r *Reader) cachedOutline(
	dir string,
	ref string,
	head string,
) (
	files []scan.FileOutline,
	err error,
) {
	files, err = r.outlines.Get(diffcache.CacheKey{Dir: dir, Ref: ref, Head: head}, r.scan)
	return slices.Clone(files), err
}

func (r *Reader) scan(key diffcache.CacheKey) (
	files []scan.FileOutline,
	err error,
) {
	out, err := r.git.Run(key.Dir, arg.DiffOp, arg.RenameFlag, arg.ContextFlag, key.Ref, arg.PathsFollow)
	if err != nil {
		return nil, fmt.Errorf("diff: outline: %w", err)
	}
	if err = cli.RequireSuccess("diff: review outline", out); err != nil {
		return nil, err
	}
	return scan.ScanOutline(out.Stdout), nil
}
