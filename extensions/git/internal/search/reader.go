package search

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/search/internal/hunk"
)

const (
	configFlag    = "-c"
	quotePathOff  = "core.quotePath=false"
	diffOp        = "diff"
	renameFlag    = "-M"
	noPrefixFlag  = "--no-prefix"
	contextFlag   = "-U3"
	pathsFollow   = "--"
	optionPrefix  = "-"
	missingRef    = "ref is required"
	optionRef     = "ref must not start with a dash"
	searchFailure = "search: diff"
)

type Reader struct {
	git Git
}

func New(git Git) *Reader {
	return &Reader{git: git}
}

func (r *Reader) Search(
	dir string,
	ref string,
	query string,
	opts hunk.Options,
) (
	hits []hunk.Hit,
	truncated bool,
	err error,
) {
	if err = checkRef(ref); err != nil {
		return nil, false, err
	}
	if query == "" {
		return nil, false, nil
	}
	match, err := newMatcher(query, opts)
	if err != nil {
		return nil, false, err
	}
	out, err := r.git.Run(dir, configFlag, quotePathOff, diffOp, renameFlag, noPrefixFlag, contextFlag, ref, pathsFollow)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", searchFailure, err)
	}
	parsed := &hunk.Scan{Match: match, Limit: opts.Limit}
	parsed.Run(out.Stdout)
	if parsed.Truncated {
		return parsed.Hits, true, nil
	}
	if err = cli.RequireSuccess(searchFailure, out); err != nil {
		return nil, false, err
	}
	return parsed.Hits, false, nil
}

func checkRef(ref string) error {
	if ref == "" {
		return InvalidError{Reason: missingRef}
	}
	if strings.HasPrefix(ref, optionPrefix) {
		return InvalidError{Reason: optionRef}
	}
	return nil
}

const caseInsensitive = "(?i)"

func newMatcher(
	query string,
	opts hunk.Options,
) (
	match func(string) bool,
	err error,
) {
	if !opts.Regex && opts.CaseSensitive {
		return func(line string) bool { return strings.Contains(line, query) }, nil
	}
	pattern := query
	if !opts.Regex {
		pattern = regexp.QuoteMeta(query)
	}
	if !opts.CaseSensitive {
		pattern = caseInsensitive + pattern
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, InvalidError{Reason: "pattern " + query + ": " + err.Error()}
	}
	return compiled.MatchString, nil
}
