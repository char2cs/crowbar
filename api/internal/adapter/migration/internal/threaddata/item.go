package threaddata

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const (
	movedFiles    = "moved_files"
	rewrittenRefs = "rewritten_refs"
	threadKeyRoot = "threads/"
)

type item struct {
	thread  string
	sources []source
}

func (i item) key() (
	key string,
) {
	return threadKeyRoot + i.thread
}

func (i item) copyAcross(
	ctx context.Context,
	transcripts transcripts,
) (
	counts tally.Counts,
	err error,
) {
	counts = tally.Counts{}
	for _, source := range i.sources {
		copied, err := copyTree(source.from, source.to)
		if err != nil {
			return nil, err
		}
		counts[movedFiles] += copied
	}
	rewritten, err := transcripts.rewrite(ctx, i.thread)
	if err != nil {
		return nil, err
	}
	counts[rewrittenRefs] = rewritten
	return counts, nil
}

func (i item) removeOriginals() (
	err error,
) {
	for _, source := range i.sources {
		if source.kept {
			continue
		}
		if err := os.RemoveAll(source.from); err != nil {
			return fmt.Errorf("%s: remove %s: %w", dataScope, source.from, err)
		}
	}
	return nil
}
