package diff

import (
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	pathspecChunkBytes = 96 * 1024
	pathspecSeparator  = 1
	firstGroup         = 1
)

func (r *Reader) pathspecCounts(
	dir string,
	ref string,
	stale []Summary,
) (
	counts map[string]count,
	err error,
) {
	counts = make(map[string]count, len(stale))
	for _, chunk := range chunkPathspecs(stale) {
		args := append([]string{diffOp, numstatFlag, renameFlag, nulFlag, ref, pathsFollow}, chunk...)
		out, runErr := r.git.Run(dir, args...)
		if runErr != nil {
			return nil, fmt.Errorf("diff: dirty numstat: %w", runErr)
		}
		if err = cli.RequireSuccess("diff: dirty numstat", out); err != nil {
			return nil, err
		}
		maps.Copy(counts, parseNumstat(out.Stdout))
	}
	return counts, nil
}

func chunkPathspecs(stale []Summary) (chunks [][]string) {
	groups := make([][]string, len(stale))
	for i, entry := range stale {
		groups[i] = entryPathspecs(entry)
	}
	for len(groups) > 0 {
		take := chunkLength(groups)
		chunks = append(chunks, slices.Concat(groups[:take]...))
		groups = groups[take:]
	}
	return chunks
}

func chunkLength(groups [][]string) int {
	used := 0
	overflowAt := slices.IndexFunc(groups, func(group []string) bool {
		used += pathspecsSize(group)
		return used > pathspecChunkBytes
	})
	switch {
	case overflowAt < 0:
		return len(groups)
	case overflowAt == 0:
		return firstGroup
	}
	return overflowAt
}

func entryPathspecs(entry Summary) []string {
	if entry.OldPath == "" {
		return []string{literalPathspec + entry.Path}
	}
	return []string{literalPathspec + entry.Path, literalPathspec + entry.OldPath}
}

func pathspecsSize(specs []string) (size int) {
	for _, spec := range specs {
		size += len(spec) + pathspecSeparator
	}
	return size
}
