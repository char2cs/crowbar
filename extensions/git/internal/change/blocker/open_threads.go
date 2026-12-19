package blocker

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type OpenThreads struct {
	ByPath map[string]int
	Total  int
}

func CountOpen(threads []review.Thread) (open OpenThreads) {
	open = OpenThreads{ByPath: map[string]int{}}
	for _, thread := range threads {
		if thread.IsResolved() {
			continue
		}
		open.Total++
		if thread.FilePath != "" {
			open.ByPath[thread.FilePath]++
		}
	}
	return open
}
