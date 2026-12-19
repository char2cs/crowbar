package ledger

import (
	"slices"

	recordpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type FolderChange struct {
	Name   event.Name
	Record recordpkg.FolderRecord
}

func (c FolderChange) Gone() bool {
	return c.Name == event.FolderDeleted
}

func DiffFolders(
	before Aggregate,
	after Aggregate,
) (
	changes []FolderChange,
) {
	previous := foldersByID(before)
	current := foldersByID(after)
	for _, record := range after.Folders {
		was, known := previous[record.ID]
		switch {
		case !known:
			changes = append(changes, FolderChange{Name: event.FolderCreated, Record: record})
		case was != record || !slices.Equal(before.Ignore[record.ID], after.Ignore[record.ID]):
			changes = append(changes, FolderChange{Name: event.FolderChanged, Record: record})
		}
	}
	for _, record := range before.Folders {
		if _, kept := current[record.ID]; !kept {
			changes = append(changes, FolderChange{Name: event.FolderDeleted, Record: record})
		}
	}
	return changes
}

func foldersByID(
	a Aggregate,
) (
	byID map[string]recordpkg.FolderRecord,
) {
	byID = make(map[string]recordpkg.FolderRecord, len(a.Folders))
	for _, record := range a.Folders {
		byID[record.ID] = record
	}
	return byID
}
