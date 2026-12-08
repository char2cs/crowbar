package migration

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	movedFiles    = "moved_files"
	rewrittenRefs = "rewritten_refs"
	threadKeyRoot = "threads/"
)

type dataItem struct {
	thread  string
	sources []dataSource
}

func (i dataItem) key() (
	key string,
) {
	return threadKeyRoot + i.thread
}

func (i dataItem) copyAcross(
	ctx context.Context,
	transcripts dataTranscripts,
) (
	counts migrate.Counts,
	err error,
) {
	counts = migrate.Counts{}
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

func (i dataItem) removeOriginals() (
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
