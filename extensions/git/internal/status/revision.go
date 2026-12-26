package status

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

func (r *Reader) MergeBase(
	dir string,
	a string,
	b string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, mergeBaseOp, a, b)
	if err != nil {
		return "", err
	}
	if err := cli.RequireSuccess(mergeBaseOp, out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Stdout), nil
}

const (
	conflictExit  = 1
	cherryOp      = "cherry"
	droppedMark   = "- "
	keptMark      = "+ "
	hashObjectOp  = "hash-object"
	standInCommit = "tree %s\n%sauthor %s\ncommitter %s\n\nreplay\n"
	standInLine   = "parent %s\n"
	standInAuthor = "crowbar <crowbar@localhost> 0 +0000"

	writeTreeMajor = 2
	writeTreeMinor = 38
	unrelatedFlag  = "--allow-unrelated-histories"
	versionOp      = "version"
	versionPrefix  = "git version "
)

func (r *Reader) Conflicts(
	dir string,
	base string,
) (
	clashes bool,
	err error,
) {
	out, err := r.mergeTree(dir, base, "HEAD")
	if err != nil {
		return false, fmt.Errorf("status: merge against %s: %w", base, err)
	}
	return out.ExitCode == conflictExit, nil
}

func (r *Reader) RebaseConflicts(
	dir string,
	base string,
) (
	clashes bool,
	err error,
) {
	clashes, err = r.Conflicts(dir, base)
	if err != nil || !clashes {
		return false, err
	}
	kept, picked, err := r.unpicked(dir, base)
	if err != nil {
		return false, fmt.Errorf("status: commits %s already has: %w", base, err)
	}
	if !picked {
		return true, nil
	}
	return r.replayClashes(dir, base, kept)
}

func (r *Reader) unpicked(
	dir string,
	base string,
) (
	kept []string,
	picked bool,
	err error,
) {
	out, err := r.git.Run(dir, cherryOp, base, "HEAD")
	if err != nil {
		return nil, false, err
	}
	if err := cli.RequireSuccess(cherryOp, out); err != nil {
		return nil, false, err
	}
	for line := range strings.SplitSeq(out.Stdout, "\n") {
		if commit, found := strings.CutPrefix(line, keptMark); found {
			kept = append(kept, commit)
		}
		picked = picked || strings.HasPrefix(line, droppedMark)
	}
	return kept, picked, nil
}

func (r *Reader) replayClashes(
	dir string,
	onto string,
	commits []string,
) (
	clashes bool,
	err error,
) {
	tree, err := r.RevParse(dir, onto+treeSuffix)
	if err != nil {
		return false, fmt.Errorf("status: tree of %s: %w", onto, err)
	}
	parents, err := r.parentsSince(dir, onto)
	if err != nil {
		return false, fmt.Errorf("status: parents since %s: %w", onto, err)
	}
	for _, commit := range commits {
		out, err := r.replay(dir, tree, parents[commit], commit)
		if err != nil {
			return false, fmt.Errorf("status: replay %s: %w", commit, err)
		}
		if out.ExitCode == conflictExit {
			return true, nil
		}
		tree, _, _ = strings.Cut(out.Stdout, "\n")
	}
	return false, nil
}

func (r *Reader) parentsSince(
	dir string,
	onto string,
) (
	parents map[string]string,
	err error,
) {
	out, err := r.git.Run(dir, revListOp, "--parents", onto+"..HEAD")
	if err != nil {
		return nil, err
	}
	if err := cli.RequireSuccess(revListOp, out); err != nil {
		return nil, err
	}
	parents = map[string]string{}
	for line := range strings.SplitSeq(out.Stdout, "\n") {
		commit, rest, _ := strings.Cut(line, " ")
		parents[commit], _, _ = strings.Cut(rest, " ")
	}
	return parents, nil
}

func (r *Reader) replay(
	dir string,
	tree string,
	parent string,
	commit string,
) (
	out cli.Result,
	err error,
) {
	if parent == "" {
		return r.replayOnto(dir, standIn(tree, ""), []string{unrelatedFlag}, commit)
	}
	return r.replayOnto(dir, standIn(tree, fmt.Sprintf(standInLine, parent)), nil, commit)
}

func standIn(
	tree string,
	parents string,
) []byte {
	return fmt.Appendf(nil, standInCommit, tree, parents, standInAuthor, standInAuthor)
}

func (r *Reader) replayOnto(
	dir string,
	object []byte,
	flags []string,
	commit string,
) (
	out cli.Result,
	err error,
) {
	made, err := r.git.Feed(dir, object, hashObjectOp, "-t", "commit", "-w", "--stdin")
	if err != nil {
		return cli.Result{}, err
	}
	if err := cli.RequireSuccess(hashObjectOp, made); err != nil {
		return cli.Result{}, err
	}
	return r.mergeTree(dir, append(flags, strings.TrimSpace(made.Stdout), commit)...)
}

func (r *Reader) mergeTree(
	dir string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	out, err = r.git.Run(dir, append([]string{mergeTreeOp, writeTreeFlag}, args...)...)
	answered := out.ExitCode == conflictExit && strings.TrimSpace(out.Stdout) != ""
	if err != nil || answered {
		return out, err
	}
	failed := cli.RequireSuccess(mergeTreeOp, out)
	if failed == nil {
		return out, nil
	}
	old, err := r.cannotWriteTrees(dir)
	if err != nil {
		return out, errors.Join(failed, err)
	}
	if old {
		return out, nil
	}
	return out, failed
}

func (r *Reader) cannotWriteTrees(dir string) (
	old bool,
	err error,
) {
	if r.old != nil {
		return *r.old, nil
	}
	out, err := r.git.Run(dir, versionOp)
	if err != nil {
		return false, fmt.Errorf("status: git version: %w", err)
	}
	major, minor, known := versionOf(out.Stdout)
	if !known {
		return false, nil
	}
	old = major < writeTreeMajor || major == writeTreeMajor && minor < writeTreeMinor
	r.old = &old
	return old, nil
}

const versionParts = 3

func versionOf(text string) (
	major int,
	minor int,
	known bool,
) {
	number, found := strings.CutPrefix(text, versionPrefix)
	parts := strings.SplitN(number, ".", versionParts)
	if !found || len(parts) < 2 {
		return 0, 0, false
	}
	major, majorErr := strconv.Atoi(parts[0])
	minor, minorErr := strconv.Atoi(strings.TrimSpace(parts[1]))
	return major, minor, errors.Join(majorErr, minorErr) == nil
}

const revParseOp = "rev-parse"

var ErrRevisionNotFound = errors.New("revision not found")

func (r *Reader) RevParse(
	dir string,
	rev string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, revParseOp, "--verify", "--quiet", rev)
	if err != nil {
		return "", err
	}
	if out.ExitCode == 1 && strings.TrimSpace(out.Stdout) == "" {
		return "", fmt.Errorf("%s %s: %w", revParseOp, rev, ErrRevisionNotFound)
	}
	if err := cli.RequireSuccess(revParseOp, out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Stdout), nil
}

const (
	originPrefix = "origin/"
	commitIDLen  = 40
	hexDigits    = "0123456789abcdefABCDEF"
	revListOp    = "rev-list"
	mergeBaseOp  = "merge-base"
)

func (r *Reader) ForkPoint(
	dir string,
	base string,
) (
	point porcelain.ForkPoint,
	err error,
) {
	shared, err := r.sharedPoint(dir, base)
	if err != nil {
		return porcelain.ForkPoint{}, err
	}
	point, err = r.landedPoint(dir, base, shared)
	if err != nil || point.Commit == shared.Commit {
		return point, err
	}
	held, err := r.holds(dir, base, point.Commit)
	if err != nil {
		return porcelain.ForkPoint{}, fmt.Errorf("status: what %s holds: %w", base, err)
	}
	if !held {
		return shared, nil
	}
	return point, nil
}

func (r *Reader) landedPoint(
	dir string,
	base string,
	shared porcelain.ForkPoint,
) (
	porcelain.ForkPoint,
	error,
) {
	if shared.Commit == "" {
		return shared, nil
	}
	return r.advanced(dir, base, shared)
}

func (r *Reader) sharedPoint(
	dir string,
	base string,
) (
	point porcelain.ForkPoint,
	err error,
) {
	if base == "" {
		return r.unforked(dir)
	}
	found, err := r.candidates(dir, base)
	if err != nil {
		return porcelain.ForkPoint{}, err
	}
	for _, c := range found {
		commit, err := r.mergeBaseOrEmpty(dir, c.ref)
		if err != nil {
			return porcelain.ForkPoint{}, err
		}
		if commit != "" {
			return porcelain.ForkPoint{Commit: commit, HasCommits: c.ahead > 0}, nil
		}
	}
	return r.unforked(dir)
}

func (r *Reader) unforked(dir string) (
	point porcelain.ForkPoint,
	err error,
) {
	out, err := r.git.Run(dir, revListOp, "--count", "HEAD")
	if err != nil {
		return porcelain.ForkPoint{}, err
	}
	count, ok := parseCount(out)
	return porcelain.ForkPoint{HasCommits: ok && count > 0}, nil
}

func (r *Reader) candidates(
	dir string,
	base string,
) (
	found []candidate,
	err error,
) {
	for _, ref := range baseRefs(base) {
		out, err := r.git.Run(dir, revListOp, "--count", ref+"..HEAD")
		if err != nil {
			return nil, err
		}
		if ahead, ok := parseCount(out); ok {
			found = append(found, candidate{ref: ref, ahead: ahead})
		}
	}
	slices.SortStableFunc(found, byAhead)
	return found, nil
}

func (r *Reader) mergeBaseOrEmpty(
	dir string,
	ref string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, mergeBaseOp, ref, "HEAD")
	if err != nil {
		return "", err
	}
	if out.ExitCode != 0 {
		return "", nil
	}
	return strings.TrimSpace(out.Stdout), nil
}

func parseCount(out cli.Result) (
	count int,
	ok bool,
) {
	if out.ExitCode != 0 {
		return 0, false
	}
	count, err := strconv.Atoi(strings.TrimSpace(out.Stdout))
	return count, err == nil
}

func baseRefs(base string) []string {
	if isCommitID(base) {
		return []string{base}
	}
	return []string{originPrefix + base, base}
}

func isCommitID(s string) bool {
	if len(s) != commitIDLen {
		return false
	}
	return !strings.ContainsFunc(s, func(c rune) bool {
		return !strings.ContainsRune(hexDigits, c)
	})
}

func byAhead(
	a candidate,
	b candidate,
) int {
	return cmp.Compare(a.ahead, b.ahead)
}
