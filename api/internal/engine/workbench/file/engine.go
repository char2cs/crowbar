package file

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/content"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/mutate"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/pathlock"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/sink"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/follow"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/registry"
)

type Engine struct {
	registry *registry.Registry
	host     *watch.Host
	writes   *pathlock.Table
}

func New(
	emitter Emitter,
) *Engine {
	ctx := context.Background()
	dispatcher := sink.New(emitter)
	return &Engine{
		registry: registry.NewRegistry(ctx, registry.NewTreeProcs(dispatcher, ignoreSkip), registry.SystemTimer),
		host:     watch.NewHost(ctx, dispatcher, follow.NewFile),
		writes:   pathlock.New(),
	}
}

func (e *Engine) Tree(
	root string,
	dir string,
) (
	nodes []Node,
	err error,
) {
	return tree.List(root, dir)
}

func (e *Engine) ReadContent(
	root string,
	path string,
) (
	fileContent Content,
	err error,
) {
	return content.Read(root, path)
}

func (e *Engine) WriteContent(
	ctx context.Context,
	root string,
	path string,
	change Replacement,
) (
	version string,
	err error,
) {
	return content.Write(ctx, e.writes, root, path, change)
}

func (e *Engine) ReadHostContent(
	absPath string,
) (
	fileContent Content,
	err error,
) {
	return content.ReadAbs(absPath)
}

func (e *Engine) WriteHostContent(
	ctx context.Context,
	absPath string,
	change Replacement,
) (
	version string,
	err error,
) {
	return content.WriteAbs(ctx, e.writes, absPath, change)
}

func (e *Engine) CreateFile(
	root string,
	path string,
) error {
	return mutate.CreateFile(root, path)
}

func (e *Engine) CreateDir(
	root string,
	path string,
) error {
	return mutate.CreateDir(root, path)
}

func (e *Engine) Copy(
	root string,
	source string,
	dest string,
) error {
	return mutate.Copy(root, source, dest)
}

func (e *Engine) Rename(
	root string,
	oldPath string,
	newPath string,
) error {
	release, err := e.writes.Tree(context.Background(), append(entryPaths(root, oldPath), entryPaths(root, newPath)...)...)
	if err != nil {
		return fmt.Errorf("file: rename %s: %w", oldPath, err)
	}
	defer release()
	return mutate.Rename(root, oldPath, newPath)
}

func (e *Engine) Delete(
	root string,
	path string,
) error {
	release, err := e.writes.Tree(context.Background(), entryPaths(root, path)...)
	if err != nil {
		return fmt.Errorf("file: delete %s: %w", path, err)
	}
	defer release()
	return mutate.Delete(root, path)
}

func entryPaths(
	root string,
	path string,
) []string {
	entry := filepath.Join(root, path)
	return []string{entry, filepath.Join(Canonical(filepath.Dir(entry)), filepath.Base(entry))}
}

func (e *Engine) Watch(
	path string,
	key string,
	ignoreGlobs []string,
	ignorePatterns []string,
) error {
	return e.registry.Watch(path, key, ignoreGlobs, ignorePatterns)
}

func (e *Engine) WatchFolder(
	path string,
	key string,
	ignoreGlobs []string,
	ignorePatterns []string,
) error {
	return e.registry.WatchFolder(path, key, ignoreGlobs, ignorePatterns)
}

func (e *Engine) Unwatch(
	key string,
) {
	e.registry.Unwatch(key)
}

func (e *Engine) WatchFile(
	path string,
) error {
	return e.host.Watch(path)
}

func (e *Engine) UnwatchFile(
	path string,
) {
	e.host.Unwatch(path)
}

func (e *Engine) Arrivals(
	ctx context.Context,
	dir string,
) (
	signals <-chan struct{},
	err error,
) {
	return follow.Arrivals(ctx, dir)
}

func (e *Engine) Close() {
	e.registry.Close()
	e.host.Close()
}
