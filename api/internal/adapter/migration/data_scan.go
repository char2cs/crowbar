package migration

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/paths"
)

const (
	dataScope       = "thread-data"
	chatsRoot       = "chats"
	relayName       = "relay"
	attachmentsName = "attachments"
	storagesGlob    = "projects/*/*/workspaces/*/storages"
)

func dataItems(
	h home.Home,
) (
	items []dataItem,
	err error,
) {
	found := map[string][]dataSource{}
	if err := collectChatSources(h, found); err != nil {
		return nil, err
	}
	if err := collectTerminalSources(h, found); err != nil {
		return nil, err
	}
	for _, thread := range slices.Sorted(maps.Keys(found)) {
		items = append(items, dataItem{thread: thread, sources: found[thread]})
	}
	return items, nil
}

func collectChatSources(
	h home.Home,
	found map[string][]dataSource,
) (
	err error,
) {
	dirs, err := filepath.Glob(filepath.Join(h.Root(), chatsRoot, "*"))
	if err != nil {
		return fmt.Errorf("%s: scan chats: %w", dataScope, err)
	}
	for _, dir := range dirs {
		thread := filepath.Base(dir)
		candidates := []dataSource{
			{from: filepath.Join(dir, relayName), to: paths.RelayDir(h.Root(), thread)},
			{from: filepath.Join(dir, PromptsDir), to: filepath.Join(paths.ThreadDir(h.Root(), thread), PromptsDir)},
			{from: filepath.Join(dir, attachmentsName), to: paths.AttachmentsDir(h.Root(), thread), kept: true},
		}
		present, err := presentDirs(candidates)
		if err != nil {
			return err
		}
		addSources(found, thread, present)
	}
	return nil
}

func collectTerminalSources(
	h home.Home,
	found map[string][]dataSource,
) (
	err error,
) {
	dirs, err := filepath.Glob(filepath.Join(h.Root(), filepath.FromSlash(storagesGlob)))
	if err != nil {
		return fmt.Errorf("%s: scan terminal buffers: %w", dataScope, err)
	}
	for _, dir := range dirs {
		thread := filepath.Base(filepath.Dir(dir))
		candidates := []dataSource{{from: dir, to: paths.TerminalDir(h.Root(), thread)}}
		present, err := presentDirs(candidates)
		if err != nil {
			return err
		}
		addSources(found, thread, present)
	}
	return nil
}

func presentDirs(
	candidates []dataSource,
) (
	present []dataSource,
	err error,
) {
	for _, candidate := range candidates {
		info, err := os.Stat(candidate.from)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", dataScope, candidate.from, err)
		}
		if info.IsDir() {
			present = append(present, candidate)
		}
	}
	return present, nil
}

func addSources(
	found map[string][]dataSource,
	thread string,
	sources []dataSource,
) {
	if len(sources) == 0 {
		return
	}
	found[thread] = append(found[thread], sources...)
}
