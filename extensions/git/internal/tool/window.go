package tool

import "fmt"

const (
	defaultThreadPage = 20
	maxThreadPage     = 50
	defaultScopeFiles = 100
	maxScopeFiles     = 300
)

type window struct {
	start int
	end   int
	total int
}

func (w window) complete() bool {
	return w.start == 0 && w.end == w.total
}

func (w window) empty() bool {
	return w.start >= w.end
}

func forwardWindow(
	total int,
	offset int,
	limit int,
	fallback int,
	ceiling int,
) window {
	size := fallback
	if limit > 0 {
		size = min(limit, ceiling)
	}
	start := min(max(offset, 0), total)
	return window{start: start, end: min(start+size, total), total: total}
}

func forwardNote(
	noun string,
	tool string,
	w window,
) string {
	switch {
	case w.total == 0:
		return ""
	case w.empty():
		return fmt.Sprintf(
			"No %s at that offset; there are %d in total. Call %s with offset below %d.\n",
			noun, w.total, tool, w.total,
		)
	case w.complete():
		return fmt.Sprintf("Showing all %d %s.\n", w.total, noun)
	case w.end >= w.total:
		return fmt.Sprintf(
			"Showing %s %d-%d of %d. This is the last page.\n",
			noun, w.start+1, w.end, w.total,
		)
	}
	return fmt.Sprintf(
		"Showing %s %d-%d of %d. %d not shown — call %s with offset=%d for the next page.\n",
		noun, w.start+1, w.end, w.total, w.total-w.end, tool, w.end,
	)
}
