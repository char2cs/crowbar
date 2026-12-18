package tool

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	maxBodyChars         = 4000
	maxAnchorRangesShown = 8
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

func checkBody(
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

func parseSide(raw string) (
	side Side,
	err error,
) {
	side = Side(raw)
	if side == SideLeft || side == SideRight {
		return side, nil
	}
	return "", problem.Invalid(fmt.Sprintf(badSide, raw))
}

func checkRange(
	start int,
	end int,
) error {
	if start < 1 || end < start {
		return problem.Invalid(fmt.Sprintf(badRange, start, end))
	}
	return nil
}

func validateAnchor(
	outline []FileOutline,
	path string,
	start int,
	end int,
	side Side,
) error {
	index := slices.IndexFunc(outline, func(file FileOutline) bool {
		return file.named(path)
	})
	if index < 0 {
		return problem.Invalid(fmt.Sprintf(unreviewed, path))
	}
	file := outline[index]
	if file.holds(start, end, side) {
		return nil
	}
	return rejection(file, path, start, end, side)
}

func rejection(
	file FileOutline,
	path string,
	start int,
	end int,
	side Side,
) error {
	ranges := file.ranges(side)
	if len(ranges) == 0 {
		return sidelessRejection(file, path, start, end, side)
	}
	shown, hidden := nearestRanges(ranges, start, end)
	return problem.Invalid(fmt.Sprintf(
		outsideHunk,
		start, end, path, side, path, side, joinSpans(shown), caveat(hidden, file),
	))
}

func sidelessRejection(
	file FileOutline,
	path string,
	start int,
	end int,
	side Side,
) error {
	other := side.other()
	elsewhere := file.ranges(other)
	if len(elsewhere) == 0 {
		return problem.Invalid(fmt.Sprintf(binaryFile, start, end, path))
	}
	shown, hidden := nearestRanges(elsewhere, start, end)
	return problem.Invalid(fmt.Sprintf(
		wrongSide,
		start, end, path, side, other, joinSpans(shown), caveat(hidden, file), other,
	))
}

func nearestRanges(
	ranges []span,
	start int,
	end int,
) (
	shown []span,
	hidden int,
) {
	if len(ranges) <= maxAnchorRangesShown {
		return ranges, 0
	}
	first := closestRange(ranges, start, end) - maxAnchorRangesShown/2
	first = min(max(first, 0), len(ranges)-maxAnchorRangesShown)
	return ranges[first : first+maxAnchorRangesShown], len(ranges) - maxAnchorRangesShown
}

func closestRange(
	ranges []span,
	start int,
	end int,
) (
	best int,
) {
	bestGap := -1
	for index, found := range ranges {
		gap := found.gap(start, end)
		if bestGap < 0 || gap < bestGap {
			best, bestGap = index, gap
		}
	}
	return best
}

func caveat(
	hidden int,
	file FileOutline,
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
