package invoke

import "fmt"

const (
	DefaultThreadPage = 20
	MaxThreadPage     = 50
	DefaultScopeFiles = 100
	MaxScopeFiles     = 300
)

type window struct {
	Start int
	End   int
	Total int
}

func (w window) complete() bool {
	return w.Start == 0 && w.End == w.Total
}

func (w window) Empty() bool {
	return w.Start >= w.End
}

func PageSize(
	limit int,
	fallback int,
	ceiling int,
) int {
	if limit > 0 {
		return min(limit, ceiling)
	}
	return fallback
}

func ForwardWindow(
	total int,
	offset int,
	size int,
) window {
	start := min(max(offset, 0), total)
	return window{Start: start, End: min(start+size, total), Total: total}
}

func ForwardNote(
	noun string,
	tool string,
	w window,
) string {
	switch {
	case w.Total == 0:
		return ""
	case w.Empty():
		return fmt.Sprintf(
			"No %s at that offset; there are %d in total. Call %s with offset below %d.\n",
			noun, w.Total, tool, w.Total,
		)
	case w.complete():
		return fmt.Sprintf("Showing all %d %s.\n", w.Total, noun)
	case w.End >= w.Total:
		return fmt.Sprintf(
			"Showing %s %d-%d of %d. This is the last page.\n",
			noun, w.Start+1, w.End, w.Total,
		)
	}
	return fmt.Sprintf(
		"Showing %s %d-%d of %d. %d not shown — call %s with offset=%d for the next page.\n",
		noun, w.Start+1, w.End, w.Total, w.Total-w.End, tool, w.End,
	)
}
