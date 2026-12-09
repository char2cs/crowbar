package status

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	originPrefix = "origin/"
	commitIDLen  = 40
	hexDigits    = "0123456789abcdefABCDEF"
	revListOp    = "rev-list"
	mergeBaseOp  = "merge-base"
)

type ForkPoint struct {
	Commit     string
	HasCommits bool
}

func (r *Reader) ForkPoint(
	dir string,
	base string,
) (
	point ForkPoint,
	err error,
) {
	if base == "" {
		return r.unforked(dir)
	}
	found, err := r.candidates(dir, base)
	if err != nil {
		return ForkPoint{}, err
	}
	for _, c := range found {
		commit, err := r.mergeBaseOrEmpty(dir, c.ref)
		if err != nil {
			return ForkPoint{}, err
		}
		if commit != "" {
			return ForkPoint{Commit: commit, HasCommits: c.ahead > 0}, nil
		}
	}
	return r.unforked(dir)
}

func (r *Reader) unforked(dir string) (
	point ForkPoint,
	err error,
) {
	out, err := r.git.Run(dir, revListOp, "--count", "HEAD")
	if err != nil {
		return ForkPoint{}, err
	}
	count, ok := parseCount(out)
	return ForkPoint{HasCommits: ok && count > 0}, nil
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
