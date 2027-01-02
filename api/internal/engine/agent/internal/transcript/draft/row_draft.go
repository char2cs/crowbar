package draft

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
)

type rowDraft struct {
	parts    map[int]string
	next     int
	numbered bool
	order    int
	dropped  int
	n        int
}

func (d *rowDraft) fold(
	deltaValue delta.RowDraftDelta,
) {
	switch {
	case deltaValue.Replace:
		d.parts = map[int]string{0: deltaValue.Text}
	case deltaValue.Kind != delta.KindAnswer:
		d.parts[deltaValue.Index] += deltaValue.Text
	case deltaValue.Numbered:
		d.numbered = true
		d.parts[deltaValue.Index] = deltaValue.Text
	default:
		d.parts[d.next] = deltaValue.Text
		d.next++
	}
}

func (d *rowDraft) trim() {
	whole := d.join(delta.KindToolOutput)
	if len(whole) <= 2*delta.ToolOutputWindow {
		return
	}
	cut := runeStartAfter(whole, len(whole)-delta.ToolOutputWindow)
	last := slices.Max(slices.Collect(maps.Keys(d.parts)))
	d.parts = map[int]string{last: whole[cut:]}
	d.dropped += cut
}

func (d *rowDraft) text(
	kind string,
	window int,
) string {
	whole := d.join(kind)
	untouched := len(whole) <= window && d.dropped == 0
	if kind != delta.KindToolOutput || untouched {
		return whole
	}
	cut := runeStartAfter(whole, max(len(whole)-window, 0))
	return fmt.Sprintf("[… %d earlier bytes not shown]\n", d.dropped+cut) + whole[cut:]
}

func (d *rowDraft) latest(
	kind string,
) string {
	if kind == delta.KindToolOutput {
		return d.text(kind, int(row.DetailPreview))
	}
	return d.shown(kind)
}

func (d *rowDraft) shown(
	kind string,
) string {
	whole := d.join(kind)
	limit := int(row.DetailPreview)
	isDetail := kind == delta.KindToolOutput || kind == delta.KindDiff
	if !isDetail || len(whole) <= limit {
		return whole
	}
	return whole[:runeStartBefore(whole, limit)]
}

func runeStartBefore(
	s string,
	cut int,
) int {
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return cut
}

func (d *rowDraft) join(
	kind string,
) string {
	indexes := slices.Sorted(maps.Keys(d.parts))
	parts := make([]string, 0, len(indexes))
	for _, i := range indexes {
		parts = append(parts, d.parts[i])
	}
	if kind == delta.KindAnswer {
		return strings.Join(parts, "")
	}
	return strings.Join(parts, delta.OutputSeparator)
}

func runeStartAfter(
	s string,
	cut int,
) int {
	for cut < len(s) && !utf8.RuneStart(s[cut]) {
		cut++
	}
	return cut
}
