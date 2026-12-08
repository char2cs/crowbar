package transcript

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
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
	delta RowDraftDelta,
) {
	switch {
	case delta.Replace:
		d.parts = map[int]string{0: delta.Text}
	case delta.Kind != KindAnswer:
		d.parts[delta.Index] += delta.Text
	case delta.Numbered:
		d.numbered = true
		d.parts[delta.Index] = delta.Text
	default:
		d.parts[d.next] = delta.Text
		d.next++
	}
}

func (d *rowDraft) trim() {
	whole := d.join(KindToolOutput)
	if len(whole) <= 2*toolOutputWindow {
		return
	}
	cut := runeStartAfter(whole, len(whole)-toolOutputWindow)
	last := slices.Max(slices.Collect(maps.Keys(d.parts)))
	d.parts = map[int]string{last: whole[cut:]}
	d.dropped += cut
}

func (d *rowDraft) text(
	kind string,
) string {
	whole := d.join(kind)
	untouched := len(whole) <= toolOutputWindow && d.dropped == 0
	if kind != KindToolOutput || untouched {
		return whole
	}
	cut := runeStartAfter(whole, max(len(whole)-toolOutputWindow, 0))
	return fmt.Sprintf("[… %d earlier bytes not shown]\n", d.dropped+cut) + whole[cut:]
}

func (d *rowDraft) join(
	kind string,
) string {
	indexes := slices.Sorted(maps.Keys(d.parts))
	parts := make([]string, 0, len(indexes))
	for _, i := range indexes {
		parts = append(parts, d.parts[i])
	}
	if kind == KindAnswer {
		return strings.Join(parts, "")
	}
	return strings.Join(parts, outputSeparator)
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
