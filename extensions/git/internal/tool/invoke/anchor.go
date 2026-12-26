package invoke

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

const (
	maxBodyChars         = 4000
	maxAnchorRangesShown = 8
	rangesBeforeClosest  = maxAnchorRangesShown / 2
	emptyBody            = "agenttools: %s: body must not be empty"
	longBody             = "agenttools: %s: body is %d characters, over the %d-character limit; " +
		"shorten it and call again"
	badSide  = "agenttools: post_review_comment: side must be \"left\" or \"right\", got %q"
	badRange = "agenttools: post_review_comment: startLine %d and endLine %d are not a line range; " +
		"lines are 1-based and endLine must not precede startLine"
	unreviewed  = "agenttools: %s is not part of this review; call get_review_scope for the changed files"
	outsideHunk = "agenttools: post_review_comment: lines %d-%d of %s are not inside a single changed hunk " +
		"on the %s side. A comment must sit entirely within ONE changed range — a range that " +
		"spans two hunks, or that covers the unchanged lines between them, is refused. The " +
		"changed ranges of %s on the %s side are: %s%s. Re-anchor inside one of them; " +
		"get_review_scope lists the files this review covers."
	binaryFile = "agenttools: post_review_comment: lines %d-%d of %s cannot be anchored: git reports no " +
		"line-level changes for this file on either side, which is what a binary file looks " +
		"like. It cannot carry an anchored comment; get_review_scope lists the files that can."
	wrongSide = "agenttools: post_review_comment: lines %d-%d of %s cannot be anchored on the %s side: that " +
		"side of the file has no changed lines at all. It changed only on the %s side, where the " +
		"ranges are: %s%s. Re-anchor with side=%q."
	hiddenRanges  = " (%d further changed ranges in this file are not listed)"
	partialRanges = " (this file has more hunks than the review's outline collected, so ranges below " +
		"the last one listed are unknown)"
)

func CheckBody(
	tool string,
	body string,
) error {
	if strings.TrimSpace(body) == "" {
		return problem.Invalid(fmt.Sprintf(emptyBody, tool))
	}
	if count := utf8.RuneCountInString(body); count > maxBodyChars {
		return problem.Invalid(fmt.Sprintf(longBody, tool, count, maxBodyChars))
	}
	return nil
}

func ParseSide(raw string) (
	side thread.Side,
	err error,
) {
	side = thread.Side(raw)
	if side == thread.SideLeft || side == thread.SideRight {
		return side, nil
	}
	return "", problem.Invalid(fmt.Sprintf(badSide, raw))
}

func CheckRange(
	start int,
	end int,
) error {
	if start < 1 || end < start {
		return problem.Invalid(fmt.Sprintf(badRange, start, end))
	}
	return nil
}

func ValidateAnchor(
	outline []filescope.FileOutline,
	path string,
	start int,
	end int,
	side thread.Side,
) error {
	index := slices.IndexFunc(outline, func(file filescope.FileOutline) bool {
		return file.Named(path)
	})
	if index < 0 {
		return problem.Invalid(fmt.Sprintf(unreviewed, path))
	}
	file := outline[index]
	if file.Holds(start, end, side) {
		return nil
	}
	return rejection(file, path, start, end, side)
}

func rejection(
	file filescope.FileOutline,
	path string,
	start int,
	end int,
	side thread.Side,
) error {
	ranges := file.Ranges(side)
	if len(ranges) == 0 {
		return sidelessRejection(file, path, start, end, side)
	}
	shown, hidden := nearestRanges(ranges, start, end)
	return problem.Invalid(fmt.Sprintf(
		outsideHunk,
		start, end, path, side, path, side, filescope.JoinSpans(shown), caveat(hidden, file),
	))
}

func sidelessRejection(
	file filescope.FileOutline,
	path string,
	start int,
	end int,
	side thread.Side,
) error {
	other := side.Other()
	elsewhere := file.Ranges(other)
	if len(elsewhere) == 0 {
		return problem.Invalid(fmt.Sprintf(binaryFile, start, end, path))
	}
	shown, hidden := nearestRanges(elsewhere, start, end)
	return problem.Invalid(fmt.Sprintf(
		wrongSide,
		start, end, path, side, other, filescope.JoinSpans(shown), caveat(hidden, file), other,
	))
}

func nearestRanges(
	ranges []filescope.Span,
	start int,
	end int,
) (
	shown []filescope.Span,
	hidden int,
) {
	if len(ranges) <= maxAnchorRangesShown {
		return ranges, 0
	}
	first := closestRange(ranges, start, end) - rangesBeforeClosest
	first = min(max(first, 0), len(ranges)-maxAnchorRangesShown)
	return ranges[first : first+maxAnchorRangesShown], len(ranges) - maxAnchorRangesShown
}

func closestRange(
	ranges []filescope.Span,
	start int,
	end int,
) (
	best int,
) {
	bestGap := -1
	for index, found := range ranges {
		gap := found.Gap(start, end)
		if bestGap < 0 || gap < bestGap {
			best, bestGap = index, gap
		}
	}
	return best
}

func caveat(
	hidden int,
	file filescope.FileOutline,
) string {
	var out strings.Builder
	if hidden > 0 {
		fmt.Fprintf(&out, hiddenRanges, hidden)
	}
	if file.IsPartial {
		out.WriteString(partialRanges)
	}
	return out.String()
}
