package walk

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const (
	channelDepthPerProc = 4
	producerLabel       = "search.walk.producer"
	workerLabel         = "search.walk.worker"
	closerLabel         = "search.walk.closer"
)

var ErrBadGlob = errors.New("walk: bad glob")

func Walk(
	ctx context.Context,
	repoPath string,
	skipper Skipper,
	includeGlobs []string,
	excludeGlobs []string,
) (
	paths <-chan string,
	err error,
) {
	if _, statErr := os.Lstat(repoPath); statErr != nil {
		return nil, fmt.Errorf("walk: root inaccessible %s: %w", repoPath, statErr)
	}
	if globErr := checkGlobs(slices.Concat(includeGlobs, excludeGlobs)); globErr != nil {
		return nil, globErr
	}

	workers := runtime.GOMAXPROCS(0)
	depth := workers * channelDepthPerProc
	raw := make(chan string, depth)
	found := make(chan string, depth)

	go produce(ctx, repoPath, skipper, raw)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go consume(ctx, repoPath, includeGlobs, excludeGlobs, raw, found, &wg)
	}
	go closeWhenDone(&wg, found)

	paths = found
	return paths, nil
}

func produce(
	ctx context.Context,
	repoPath string,
	skipper Skipper,
	raw chan<- string,
) {
	defer safego.Recover(producerLabel)
	defer close(raw)

	walkErr := filepath.WalkDir(repoPath, visit(ctx, skipper, raw))
	if walkErr != nil {
		slog.Warn("search: walk: producer stopped early", "repo", repoPath, "err", walkErr)
	}
}

func visit(
	ctx context.Context,
	skipper Skipper,
	raw chan<- string,
) fs.WalkDirFunc {
	return func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return skipUnreadable()
		}
		if skipper.Skip(path, entry) {
			return skipEntry(entry)
		}
		if entry.IsDir() {
			return nil
		}
		return send(ctx, raw, path)
	}
}

func skipUnreadable() error {
	return nil
}

func skipEntry(entry fs.DirEntry) error {
	if entry.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

func send(
	ctx context.Context,
	raw chan<- string,
	path string,
) error {
	select {
	case <-ctx.Done():
		return filepath.SkipAll
	case raw <- path:
		return nil
	}
}

func consume(
	ctx context.Context,
	repoPath string,
	includeGlobs []string,
	excludeGlobs []string,
	raw <-chan string,
	found chan<- string,
	wg *sync.WaitGroup,
) {
	defer safego.Recover(workerLabel)
	defer wg.Done()

	for path := range raw {
		if !passesGlobs(repoPath, path, includeGlobs, excludeGlobs) {
			continue
		}
		if !forward(ctx, found, path) {
			return
		}
	}
}

func forward(
	ctx context.Context,
	found chan<- string,
	path string,
) bool {
	select {
	case <-ctx.Done():
		return false
	case found <- path:
		return true
	}
}

func closeWhenDone(
	wg *sync.WaitGroup,
	found chan<- string,
) {
	defer safego.Recover(closerLabel)
	wg.Wait()
	close(found)
}

func checkGlobs(
	globs []string,
) error {
	for _, glob := range globs {
		if !doublestar.ValidatePattern(glob) {
			return fmt.Errorf("walk: %q: %w", glob, ErrBadGlob)
		}
	}
	return nil
}

func passesGlobs(
	repoPath string,
	absPath string,
	includeGlobs []string,
	excludeGlobs []string,
) bool {
	rel, err := filepath.Rel(repoPath, absPath)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)

	if matchesAny(excludeGlobs, rel) {
		return false
	}
	noIncludeGlobs := len(includeGlobs) == 0
	return noIncludeGlobs || matchesAny(includeGlobs, rel)
}

func matchesAny(
	globs []string,
	rel string,
) bool {
	return slices.ContainsFunc(globs, func(glob string) bool {
		return doublestar.MatchUnvalidated(glob, rel)
	})
}
