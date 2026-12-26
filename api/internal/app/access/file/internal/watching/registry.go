package watching

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/disk"
	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/port"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const globAnyDepth = "**/"

type registry struct {
	folders    port.Folders
	watcher    disk.Watcher
	subscriber string
	turns      *turns
	reissuing  sync.Mutex
	mu         sync.Mutex
	open       map[string]Watch
	reactions  map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func NewWatches(
	folders port.Folders,
	watcher disk.Watcher,
	subscriber string,
) (
	watches Watches,
) {
	r := &registry{
		folders:    folders,
		watcher:    watcher,
		subscriber: subscriber,
		turns:      newTurns(),
		open:       make(map[string]Watch),
	}
	r.reactions = map[event.Name]func(ctx context.Context, fact event.Fact) error{
		event.FolderCreated:      r.reissueInSpace,
		event.FolderChanged:      r.reissueInSpace,
		event.FolderDeleted:      r.reissueInSpace,
		event.ExtensionActivated: r.reissueEverywhere,
		event.ExtensionChanged:   r.reissueEverywhere,
	}
	return r
}

func (r *registry) Issue(
	ctx context.Context,
	entry Watch,
) error {
	r.turns.take(entry.Key)
	defer r.turns.give(entry.Key)
	previous, replacing := r.put(entry)
	err := r.issueFresh(ctx, entry)
	if err == nil {
		return nil
	}
	if replacing {
		previous.Failed = true
		r.keep(previous)
		return err
	}
	r.drop(entry.Key)
	return err
}

func (r *registry) issueFresh(
	ctx context.Context,
	entry Watch,
) error {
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
	if !r.keep(entry) {
		r.watcher.Unwatch(entry.Key)
	}
	return nil
}

func (r *registry) Close(
	key string,
) {
	r.drop(key)
	r.watcher.Unwatch(key)
}

func (r *registry) put(
	entry Watch,
) (
	previous Watch,
	replacing bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	previous, replacing = r.open[entry.Key]
	r.open[entry.Key] = entry
	return previous, replacing
}

func (r *registry) keep(
	entry Watch,
) (
	open bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, open = r.open[entry.Key]; open {
		r.open[entry.Key] = entry
	}
	return open
}

func (r *registry) drop(
	key string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.open, key)
}

func excludeGlobs() (
	globs []string,
) {
	for _, name := range workbench.DefaultExcludeNames() {
		globs = append(globs, globAnyDepth+name)
	}
	return globs
}
