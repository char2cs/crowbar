package ledger

import (
	"maps"
	"slices"

	recordpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Aggregate struct {
	Space       string                       `json:"space"`
	Folders     []recordpkg.FolderRecord     `json:"folders,omitempty"`
	Threads     []recordpkg.PlacementRecord  `json:"threads,omitempty"`
	Allocations []recordpkg.AllocationRecord `json:"allocations,omitempty"`
	Ignore      map[string][]string          `json:"ignore,omitempty"`
}

func NewAggregate(
	space string,
) Aggregate {
	return Aggregate{Space: space}
}

func (a Aggregate) Tree() (
	tree domaintree.Tree,
	err error,
) {
	folders := make([]folder.Folder, 0, len(a.Folders))
	for _, record := range a.Folders {
		restored, err := record.Folder()
		if err != nil {
			return domaintree.Tree{}, err
		}
		folders = append(folders, restored)
	}
	threads := make(map[domainthread.ID]folder.Placement, len(a.Threads))
	for _, record := range a.Threads {
		threads[domainthread.ID(record.Thread)] = record.Placement()
	}
	return domaintree.Load(a.Space, folders, threads), nil
}

func (a Aggregate) WithTree(
	tree domaintree.Tree,
) Aggregate {
	a.Space = tree.Space()
	a.Folders = nil
	for _, stored := range tree.Folders() {
		a.Folders = append(a.Folders, recordpkg.FolderRecordOf(stored))
	}
	a.Threads = nil
	placements := tree.Placements()
	for _, thread := range slices.Sorted(maps.Keys(placements)) {
		a.Threads = append(a.Threads, recordpkg.PlacementRecordOf(a.Space, thread, placements[thread]))
	}
	a.Ignore = a.ignoreWithin(tree)
	return a
}

func (a Aggregate) ignoreWithin(
	tree domaintree.Tree,
) (
	kept map[string][]string,
) {
	for id, patterns := range a.Ignore {
		if _, present := tree.Folder(id); !present {
			continue
		}
		if kept == nil {
			kept = map[string][]string{}
		}
		kept[id] = patterns
	}
	return kept
}
