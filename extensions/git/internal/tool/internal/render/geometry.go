package render

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
)

type geometry struct {
	index       map[string]filescope.FileOutline
	budget      int
	shown       int
	silent      int
	firstSilent int
}

func newGeometry(outline []filescope.FileOutline) *geometry {
	index := make(map[string]filescope.FileOutline, len(outline))
	for _, file := range outline {
		index[file.Path] = file
		if file.OldPath != "" {
			index[file.OldPath] = file
		}
	}
	return &geometry{index: index, budget: maxScopeRanges, firstSilent: -1}
}

func (g *geometry) write(
	out *strings.Builder,
	file filescope.ScopeFile,
	position int,
) {
	outlined, found := g.index[file.Path]
	if !found {
		outlined, found = g.index[file.OldPath]
	}
	if !found || !outlined.HasRanges() {
		out.WriteString(scopeNoRangesLine)
		return
	}
	if g.budget <= 0 {
		g.silence(position)
		return
	}
	line, spent := rangeLine(outlined, g.budget)
	out.WriteString(line)
	g.budget -= spent
	g.shown++
}

func (g *geometry) silence(position int) {
	if g.firstSilent < 0 {
		g.firstSilent = position
	}
	g.silent++
}

func (g *geometry) note(first int) string {
	if g.silent == 0 {
		return ""
	}
	return fmt.Sprintf(scopeSilentNote, g.shown, g.silent, first+g.firstSilent)
}
