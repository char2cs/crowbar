package store

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Aggregate struct {
	Space       string              `json:"space"`
	Folders     []FolderRecord      `json:"folders,omitempty"`
	Threads     []PlacementRecord   `json:"threads,omitempty"`
	Allocations []AllocationRecord  `json:"allocations,omitempty"`
	Ignore      map[string][]string `json:"ignore,omitempty"`
}

func NewAggregate(
	space string,
) Aggregate {
	return Aggregate{Space: space}
}

func (a Aggregate) Tree() (
	current tree.Tree,
	err error,
) {
	folders := make([]folder.Folder, 0, len(a.Folders))
	for _, record := range a.Folders {
		restored, err := record.Folder()
		if err != nil {
			return tree.Tree{}, err
		}
		folders = append(folders, restored)
	}
	threads := make(map[thread.ID]folder.Placement, len(a.Threads))
	for _, record := range a.Threads {
		threads[thread.ID(record.Thread)] = record.Placement()
	}
	return tree.Load(a.Space, folders, threads), nil
}

func (a Aggregate) WithTree(
	current tree.Tree,
) Aggregate {
	a.Space = current.Space()
	a.Folders = nil
	for _, stored := range current.Folders() {
		a.Folders = append(a.Folders, FolderRecordOf(stored))
	}
	a.Threads = nil
	placements := current.Placements()
	for _, thread := range slices.Sorted(maps.Keys(placements)) {
		a.Threads = append(a.Threads, PlacementRecordOf(a.Space, thread, placements[thread]))
	}
	a.Ignore = a.ignoreWithin(current)
	return a
}

func (a Aggregate) ignoreWithin(
	current tree.Tree,
) (
	kept map[string][]string,
) {
	for id, patterns := range a.Ignore {
		if _, present := current.Folder(id); !present {
			continue
		}
		if kept == nil {
			kept = map[string][]string{}
		}
		kept[id] = patterns
	}
	return kept
}
