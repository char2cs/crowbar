package diff

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

func (r *Reader) Files(
	dir string,
	ref string,
) (
	files []Summary,
	err error,
) {
	if err = checkRef(ref); err != nil {
		return nil, err
	}
	tree, treeErr := readWorkingTree(r.git, dir)
	if treeErr != nil {
		return r.summarize(dir, ref, nil)
	}
	files, err = r.summarize(dir, ref, tree)
	if err != nil {
		return nil, err
	}
	return tree.merge(files), nil
}

func (r *Reader) RangeFiles(
	dir string,
	ref string,
) (
	files []Summary,
	err error,
) {
	if err = checkRef(ref); err != nil {
		return nil, err
	}
	return r.summarize(dir, ref, nil)
}

func (r *Reader) summarize(
	dir string,
	ref string,
	tree *workingTree,
) (
	entries []Summary,
	err error,
) {
	out, err := r.git.Run(dir, diffOp, nameStatusFlag, renameFlag, nulFlag, ref, pathsFollow)
	if err != nil {
		return nil, fmt.Errorf("diff: list changed files: %w", err)
	}
	if err = cli.RequireSuccess("diff: file summary name-status", out); err != nil {
		return nil, err
	}
	entries = parseNameStatus(out.Stdout)
	counts, err := r.countLines(dir, ref, entries, tree)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		if found, ok := counts[entries[i].Path]; ok {
			entries[i].Additions, entries[i].Deletions = found.additions, found.deletions
		}
	}
	return entries, nil
}

func (r *Reader) countLines(
	dir string,
	ref string,
	entries []Summary,
	tree *workingTree,
) (
	counts map[string]count,
	err error,
) {
	head, cacheable := r.cacheableHead(dir, ref, tree)
	if !cacheable {
		return r.numstat(dir, diffOp, numstatFlag, renameFlag, nulFlag, ref, pathsFollow)
	}
	committed, err := r.counts.get(cacheKey{dir: dir, ref: ref, head: head}, r.treeCounts)
	if err != nil {
		return nil, err
	}
	stale := staleEntries(entries, tree.dirty(), committed)
	fresh, err := r.pathspecCounts(dir, ref, stale)
	if err != nil {
		return nil, err
	}
	return mergeCounts(entries, committed, stale, fresh), nil
}

func (r *Reader) treeCounts(key cacheKey) (
	counts map[string]count,
	err error,
) {
	return r.numstat(key.dir, diffOp, numstatFlag, renameFlag, nulFlag, key.ref, key.head, pathsFollow)
}

func (r *Reader) numstat(
	dir string,
	args ...string,
) (
	counts map[string]count,
	err error,
) {
	out, err := r.git.Run(dir, args...)
	if err != nil {
		return nil, fmt.Errorf("diff: numstat: %w", err)
	}
	if err = cli.RequireSuccess("diff: file summary numstat", out); err != nil {
		return nil, err
	}
	return parseNumstat(out.Stdout), nil
}

func (r *Reader) cacheableHead(
	dir string,
	ref string,
	tree *workingTree,
) (
	head string,
	ok bool,
) {
	if tree == nil || strings.Contains(ref, rangeMarker) {
		return "", false
	}
	return r.head(dir)
}

func (r *Reader) head(dir string) (
	head string,
	ok bool,
) {
	out, err := r.git.Run(dir, revParseOp, headRevision)
	if err != nil || out.ExitCode != 0 {
		return "", false
	}
	head = strings.TrimSpace(out.Stdout)
	return head, head != ""
}
