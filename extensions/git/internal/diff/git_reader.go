package diff

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	diffcache "github.com/char2cs/crowbar/extensions/git/internal/diff/cache"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	difftree "github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
)

type gitReader struct {
	git      port.Streams
	counts   diffcache.Cache[string]
	outlines diffcache.Cache[scan.Outline]
}

func New(git port.Streams) Reader {
	return &gitReader{
		git:      git,
		counts:   diffcache.New(func(numstat string) int { return len(numstat) }),
		outlines: diffcache.New(scan.Outline.Size),
	}
}

func (r *gitReader) Files(
	dir string,
	ref string,
) (
	files []summary.Summary,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return nil, err
	}
	workingTree, treeErr := difftree.ReadWorkingTree(r.git, dir)
	if treeErr != nil {
		return r.summarize(dir, ref, nil)
	}
	files, err = r.summarize(dir, ref, workingTree)
	if err != nil {
		return nil, err
	}
	return workingTree.Merge(files), nil
}

func (r *gitReader) RangeFiles(
	dir string,
	ref string,
) (
	files []summary.Summary,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return nil, err
	}
	return r.summarize(dir, ref, nil)
}

func (r *gitReader) summarize(
	dir string,
	ref string,
	workingTree *difftree.WorkingTree,
) (
	entries []summary.Summary,
	err error,
) {
	out, err := r.git.Run(dir, arg.DiffOp, arg.NameStatusFlag, arg.RenameFlag, arg.NulFlag, ref, arg.PathsFollow)
	if err != nil {
		return nil, fmt.Errorf("diff: list changed files: %w", err)
	}
	if err = cli.RequireSuccess("diff: file summary name-status", out); err != nil {
		return nil, err
	}
	entries = difftree.ParseNameStatus(out.Stdout)
	counts, err := r.countLines(dir, ref, entries, workingTree)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		if found, ok := counts[entries[i].Path]; ok {
			entries[i].Additions, entries[i].Deletions = found.Additions, found.Deletions
		}
	}
	return entries, nil
}

func (r *gitReader) countLines(
	dir string,
	ref string,
	entries []summary.Summary,
	workingTree *difftree.WorkingTree,
) (
	counts map[string]summary.Count,
	err error,
) {
	head, cacheable := r.cacheableHead(dir, ref, workingTree)
	if !cacheable {
		numstat, err := r.numstat(dir, arg.DiffOp, arg.NumstatFlag, arg.RenameFlag, arg.NulFlag, ref, arg.PathsFollow)
		return difftree.ParseNumstat(numstat), err
	}
	numstat, err := r.counts.Get(diffcache.Key{Dir: dir, Ref: ref, Head: head}, r.treeCounts)
	if err != nil {
		return nil, err
	}
	committed := difftree.ParseNumstat(numstat)
	stale := difftree.StaleEntries(entries, workingTree.Dirty(), committed)
	fresh, err := r.pathspecCounts(dir, ref, stale)
	if err != nil {
		return nil, err
	}
	return difftree.MergeCounts(entries, committed, stale, fresh), nil
}

func (r *gitReader) treeCounts(key diffcache.Key) (
	numstat string,
	err error,
) {
	return r.numstat(key.Dir, arg.DiffOp, arg.NumstatFlag, arg.RenameFlag, arg.NulFlag, key.Ref, key.Head, arg.PathsFollow)
}

func (r *gitReader) numstat(
	dir string,
	args ...string,
) (
	counted string,
	err error,
) {
	out, err := r.git.Run(dir, args...)
	if err != nil {
		return "", fmt.Errorf("diff: numstat: %w", err)
	}
	if err = cli.RequireSuccess("diff: file summary numstat", out); err != nil {
		return "", err
	}
	return out.Stdout, nil
}

func (r *gitReader) cacheableHead(
	dir string,
	ref string,
	workingTree *difftree.WorkingTree,
) (
	head string,
	ok bool,
) {
	if workingTree == nil || strings.Contains(ref, arg.RangeMarker) {
		return "", false
	}
	return r.Head(dir)
}

func (r *gitReader) Head(dir string) (
	head string,
	ok bool,
) {
	out, err := r.git.Run(dir, arg.RevParseOp, arg.HeadRevision)
	if err != nil || out.ExitCode != 0 {
		return "", false
	}
	head = strings.TrimSpace(out.Stdout)
	return head, head != ""
}

const (
	pathspecChunkBytes = 96 * 1024
	pathspecSeparator  = 1
	firstGroup         = 1
)

func (r *gitReader) pathspecCounts(
	dir string,
	ref string,
	stale []summary.Summary,
) (
	counts map[string]summary.Count,
	err error,
) {
	counts = make(map[string]summary.Count, len(stale))
	for _, chunk := range chunkPathspecs(stale) {
		args := append([]string{arg.DiffOp, arg.NumstatFlag, arg.RenameFlag, arg.NulFlag, ref, arg.PathsFollow}, chunk...)
		out, runErr := r.git.Run(dir, args...)
		if runErr != nil {
			return nil, fmt.Errorf("diff: dirty numstat: %w", runErr)
		}
		if err = cli.RequireSuccess("diff: dirty numstat", out); err != nil {
			return nil, err
		}
		maps.Copy(counts, difftree.ParseNumstat(out.Stdout))
	}
	return counts, nil
}

func chunkPathspecs(stale []summary.Summary) (chunks [][]string) {
	groups := make([][]string, len(stale))
	for i, entry := range stale {
		groups[i] = entryPathspecs(entry)
	}
	for len(groups) > 0 {
		take := chunkLength(groups)
		chunks = append(chunks, slices.Concat(groups[:take]...))
		groups = groups[take:]
	}
	return chunks
}

func chunkLength(groups [][]string) int {
	used := 0
	overflowAt := slices.IndexFunc(groups, func(group []string) bool {
		used += pathspecsSize(group)
		return used > pathspecChunkBytes
	})
	switch {
	case overflowAt < 0:
		return len(groups)
	case overflowAt == 0:
		return firstGroup
	}
	return overflowAt
}

func entryPathspecs(entry summary.Summary) []string {
	if entry.OldPath == "" {
		return []string{arg.LiteralPathspec + entry.Path}
	}
	return []string{arg.LiteralPathspec + entry.Path, arg.LiteralPathspec + entry.OldPath}
}

func pathspecsSize(specs []string) (size int) {
	for _, spec := range specs {
		size += len(spec) + pathspecSeparator
	}
	return size
}

const (
	defaultLogLimit = 50
	emptyRepoNotice = "does not have any commits yet"
	skipFlag        = "--skip="
	maxCountFlag    = "--max-count="
	formatFlag      = "--format="
	logFormat       = commit.RecordSeparatorByte + "%H\n%h\n%s\n%b\n" + commit.FieldSeparatorByte + "%aN\n%aE\n%aI"
)

func (r *gitReader) Log(
	dir string,
	limit int,
	skip int,
) (
	commits []commit.Commit,
	err error,
) {
	if limit <= 0 {
		limit = defaultLogLimit
	}
	out, err := r.git.Run(
		dir,
		arg.LogOp,
		fmt.Sprintf("%s%d", skipFlag, skip),
		fmt.Sprintf("%s%d", maxCountFlag, limit),
		formatFlag+logFormat,
	)
	if err != nil {
		return nil, fmt.Errorf("diff: log: %w", err)
	}
	if out.ExitCode != 0 && strings.Contains(out.Stderr, emptyRepoNotice) {
		return []commit.Commit{}, nil
	}
	if err = cli.RequireSuccess("diff: log", out); err != nil {
		return nil, err
	}
	return commit.ParseCommits(out.Stdout)
}

func (r *gitReader) Outline(
	dir string,
	ref string,
) (
	files []scan.FileOutline,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return nil, err
	}
	workingTree, treeErr := difftree.ReadWorkingTree(r.git, dir)
	if treeErr != nil {
		return r.freshOutline(dir, ref)
	}
	files, err = r.trackedOutline(dir, ref, workingTree)
	if err != nil || !workingTree.HasUntracked() {
		return files, err
	}
	binaries, err := untracked.Binaries(r.git, dir)
	if err != nil {
		return nil, err
	}
	return append(files, binaries...), nil
}

func (r *gitReader) trackedOutline(
	dir string,
	ref string,
	workingTree *difftree.WorkingTree,
) (
	files []scan.FileOutline,
	err error,
) {
	if workingTree.HasTracked() {
		return r.freshOutline(dir, ref)
	}
	head, found := r.Head(dir)
	if !found {
		return r.freshOutline(dir, ref)
	}
	return r.cachedOutline(dir, ref, head)
}

func (r *gitReader) RangeOutline(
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

func (r *gitReader) cachedOutline(
	dir string,
	ref string,
	head string,
) (
	files []scan.FileOutline,
	err error,
) {
	outline, err := r.outlines.Get(diffcache.Key{Dir: dir, Ref: ref, Head: head}, r.scan)
	return outline.Files(), err
}

func (r *gitReader) freshOutline(
	dir string,
	ref string,
) (
	files []scan.FileOutline,
	err error,
) {
	outline, err := r.scan(diffcache.Key{Dir: dir, Ref: ref})
	return outline.Files(), err
}

func (r *gitReader) scan(key diffcache.Key) (
	outline scan.Outline,
	err error,
) {
	reading := scan.NewOutline()
	out, err := r.git.Stream(key.Dir, reading, arg.DiffOp, arg.RenameFlag, arg.ContextFlag, key.Ref, arg.PathsFollow)
	if err != nil {
		return scan.Outline{}, fmt.Errorf("diff: outline: %w", err)
	}
	if err = cli.RequireSuccess("diff: review outline", out); err != nil {
		return scan.Outline{}, err
	}
	return reading.Outline(), nil
}

const missingPath = "path is required"

func (r *gitReader) Patch(
	dir string,
	ref string,
	path string,
	oldPath string,
	span hunk.Span,
) (
	patch hunk.Patch,
	err error,
) {
	if err = arg.CheckRef(ref); err != nil {
		return hunk.Patch{}, err
	}
	if path == "" {
		return hunk.Patch{}, arg.InvalidError{Reason: missingPath}
	}
	specs := entryPathspecs(summary.Summary{Path: path, OldPath: oldPath})
	window := hunk.NewWindow(span)
	out, err := r.git.Stream(dir, window, patchArgs(arg.ContextFlag, ref, specs)...)
	if err != nil {
		return hunk.Patch{}, fmt.Errorf("diff: file patch: %w", err)
	}
	if err = cli.RequireSuccess("diff: file patch", out); err != nil {
		return hunk.Patch{}, err
	}
	if window.Started() || strings.Contains(ref, arg.RangeMarker) {
		return r.completed(dir, patchArgs(arg.WiderFlag, ref, specs), window.Patch())
	}
	if err = untracked.Patch(r.git, window, dir, path); err != nil {
		return hunk.Patch{}, err
	}
	return window.Patch(), nil
}

const widerFailed = "diff: file patch with wider context"

func (r *gitReader) completed(
	dir string,
	wider []string,
	patch hunk.Patch,
) (
	checked hunk.Patch,
	err error,
) {
	if patch.Truncated || !hunk.SingleFromTop(patch.Text) {
		return patch, nil
	}
	same := hunk.NewSameText(patch.Text)
	out, err := r.git.Stream(dir, same, wider...)
	if err != nil {
		return hunk.Patch{}, fmt.Errorf("%s: %w", widerFailed, err)
	}
	if err = cli.RequireSuccess(widerFailed, out); err != nil {
		return hunk.Patch{}, err
	}
	patch.Whole = same.Same()
	return patch, nil
}

func patchArgs(
	contextFlag string,
	ref string,
	specs []string,
) []string {
	return append([]string{arg.DiffOp, arg.RenameFlag, contextFlag, ref, arg.PathsFollow}, specs...)
}
