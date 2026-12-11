package mcp

import "fmt"

const (
	defaultChatLogTurns = 20
	maxChatLogTurns     = 50
)

type coreWindow struct {
	start int
	end   int
	total int
}

func (w coreWindow) complete() bool {
	return w.start == 0 && w.end == w.total
}

func (w coreWindow) empty() bool {
	return w.start >= w.end
}

func recentWindow(
	total int,
	offset int,
	limit int,
) coreWindow {
	size := clampLimit(limit, defaultChatLogTurns, maxChatLogTurns)
	end := total - max(0, min(offset, total))
	return coreWindow{start: max(0, end-size), end: end, total: total}
}

func clampLimit(
	limit int,
	fallback int,
	ceiling int,
) int {
	if limit <= 0 {
		return fallback
	}
	return min(limit, ceiling)
}

func recentNote(
	noun string,
	tool string,
	w coreWindow,
) string {
	if w.total == 0 {
		return ""
	}
	if w.empty() {
		return fmt.Sprintf(
			"No %s at that offset; there are %d in total. Call %s with offset below %d.\n",
			noun, w.total, tool, w.total,
		)
	}
	if w.complete() {
		return fmt.Sprintf("Showing all %d %s, oldest first.\n", w.total, noun)
	}
	head := fmt.Sprintf("Showing %s %d-%d of %d, oldest first.", noun, w.start+1, w.end, w.total)
	if w.start == 0 {
		return head + " Nothing older exists.\n"
	}
	return head + fmt.Sprintf(
		" %d older %s not shown — call %s with offset=%d for the %d before these.\n",
		w.start, noun, tool, w.total-w.start, min(w.end-w.start, w.start),
	)
}
