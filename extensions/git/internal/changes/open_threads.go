package change

import "github.com/char2cs/crowbar/extensions/git/internal/review"

type openThreads struct {
	byPath map[string]int
	total  int
}

func countOpen(threads []review.Thread) (open openThreads) {
	open = openThreads{byPath: map[string]int{}}
	for _, thread := range threads {
		if thread.IsResolved() {
			continue
		}
		open.total++
		if thread.FilePath != "" {
			open.byPath[thread.FilePath]++
		}
	}
	return open
}
