package tool

import (
	"fmt"
	"strings"
)

const (
	maxScopeRangesPerFile = 6
	maxScopeRanges        = 300
	scopeRangesLegend     = "Changed line ranges follow each file, indented: right is this branch, " +
		"left the base revision, both ends inclusive. post_review_comment needs its whole anchor " +
		"inside ONE range, on the side it names.\n"
	scopeNoRangesLine = "    (no changed lines in this diff — this file cannot carry an anchored comment)\n"
	scopeBaseLine     = "This review covers everything on this branch since %s.\n"
	scopeNoFiles      = "No changed files.\n"
	scopeColumns      = "status  +adds  -dels  path\n"
	scopeFileLine     = "%s  +%d  -%d  %s\n"
	scopeSilentNote   = "Changed line ranges are listed for the first %d files below; the last %d have none " +
		"listed — call get_review_scope with offset=%d for theirs.\n"
	partialFileNote = "  (this file has more hunks than the review's outline collected; " +
		"ranges past the last one are unknown)"
)

func renderScope(
	base string,
	files []ScopeFile,
	outline []FileOutline,
	first int,
	note string,
) string {
	geom := newGeometry(outline)
	var rows strings.Builder
	for position, file := range files {
		fmt.Fprintf(&rows, scopeFileLine, file.Status, file.Additions, file.Deletions, file.Path)
		geom.write(&rows, file, position)
	}
	var out strings.Builder
	out.WriteString(note)
	out.WriteString(geom.note(first))
	fmt.Fprintf(&out, scopeBaseLine, base)
	if len(files) == 0 && note == "" {
		out.WriteString(scopeNoFiles)
	}
	if len(files) == 0 {
		return out.String()
	}
	if geom.shown > 0 {
		out.WriteString(scopeRangesLegend)
	}
	out.WriteString(scopeColumns)
	out.WriteString(rows.String())
	return out.String()
}

func rangeLine(
	file FileOutline,
	allowance int,
) (
	line string,
	spent int,
) {
	right, rightHidden := cappedRanges(file, SideRight, allowance)
	left, leftHidden := cappedRanges(file, SideLeft, allowance-len(right))
	groups := make([]string, 0, 2)
	for _, group := range []string{
		sideGroup(SideRight, right, rightHidden),
		sideGroup(SideLeft, left, leftHidden),
	} {
		if group != "" {
			groups = append(groups, group)
		}
	}
	line = "    " + strings.Join(groups, "  ")
	if file.IsPartial {
		line += partialFileNote
	}
	return line + "\n", len(right) + len(left)
}

func cappedRanges(
	file FileOutline,
	side Side,
	allowance int,
) (
	shown []span,
	hidden int,
) {
	all := file.ranges(side)
	keep := min(maxScopeRangesPerFile, max(allowance, 0))
	if len(all) <= keep {
		return all, 0
	}
	return all[:keep], len(all) - keep
}

func sideGroup(
	side Side,
	shown []span,
	hidden int,
) string {
	switch {
	case len(shown) == 0 && hidden == 0:
		return ""
	case len(shown) == 0:
		return fmt.Sprintf("%s %d ranges not shown", side, hidden)
	case hidden == 0:
		return string(side) + " " + joinSpans(shown)
	}
	return fmt.Sprintf("%s %s (+%d more)", side, joinSpans(shown), hidden)
}
