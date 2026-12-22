package watching

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/disk"
	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/port"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const globAnyDepth = "**/"

type registry struct {
	folders    port.Folders
	watcher    disk.Watcher
	subscriber string
	mu         sync.Mutex
	open       map[string]Watch
}

func NewWatches(
	folders port.Folders,
	watcher disk.Watcher,
	subscriber string,
) Watches {
	return &registry{
		folders:    folders,
		watcher:    watcher,
		subscriber: subscriber,
		open:       make(map[string]Watch),
	}
}

func (r *registry) Issue(
	ctx context.Context,
	entry Watch,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	sources, err := r.folders.IgnoreSources(ctx, entry.Space)
	if err != nil {
		return fmt.Errorf("file access: ignore patterns of space %s: %w", entry.Space, err)
	}
	entry.Patterns = Patterns(entry.Root, sources)
	return r.issue(entry)
}

func (r *registry) issue(
	entry Watch,
) error {
	if err := r.watcher.Watch(entry.Root, entry.Key, excludeGlobs(), entry.Patterns); err != nil {
		return fmt.Errorf("file access: watch %s: %w", entry.Key, err)
	}
	r.open[entry.Key] = entry
	return nil
}

func (r *registry) Close(
	key string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.open, key)
	r.watcher.Unwatch(key)
}

func excludeGlobs() (
	globs []string,
) {
	for _, name := range workbench.DefaultExcludeNames() {
		globs = append(globs, globAnyDepth+name)
	}
	return globs
}
