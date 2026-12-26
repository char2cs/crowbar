package transcript

import "fmt"

const (
	defaultChatLogTurns = 20
	maxChatLogTurns     = 50
)

type Window struct {
	Start int
	End   int
	total int
}

func (w Window) Complete() bool {
	return w.Start == 0 && w.End == w.total
}

func (w Window) Empty() bool {
	return w.Start >= w.End
}

func Recent(
	total int,
	offset int,
	limit int,
) Window {
	size := clampLimit(limit, defaultChatLogTurns, maxChatLogTurns)
	end := total - max(0, min(offset, total))
	return Window{Start: max(0, end-size), End: end, total: total}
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

func Note(
	noun string,
	tool string,
	w Window,
) string {
	if w.total == 0 {
		return ""
	}
	if w.Empty() {
		return fmt.Sprintf(
			"No %s at that offset; there are %d in total. Call %s with offset below %d.\n",
			noun, w.total, tool, w.total,
		)
	}
	if w.Complete() {
		return fmt.Sprintf("Showing all %d %s, oldest first.\n", w.total, noun)
	}
	head := fmt.Sprintf("Showing %s %d-%d of %d, oldest first.", noun, w.Start+1, w.End, w.total)
	if w.Start == 0 {
		return head + " Nothing older exists.\n"
	}
	return head + fmt.Sprintf(
		" %d older %s not shown — call %s with offset=%d for the %d before these.\n",
		w.Start, noun, tool, w.total-w.Start, min(w.End-w.Start, w.Start),
	)
}
