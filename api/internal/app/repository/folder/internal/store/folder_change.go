package store

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type folderChange struct {
	Name   event.Name
	Record FolderRecord
}

func (c folderChange) gone() bool {
	return c.Name == event.FolderDeleted
}

func diffFolders(
	before Aggregate,
	after Aggregate,
) (
	changes []folderChange,
) {
	previous := foldersByID(before)
	current := foldersByID(after)
	for _, record := range after.Folders {
		was, known := previous[record.ID]
		switch {
		case !known:
			changes = append(changes, folderChange{Name: event.FolderCreated, Record: record})
		case was != record || !slices.Equal(before.Ignore[record.ID], after.Ignore[record.ID]):
			changes = append(changes, folderChange{Name: event.FolderChanged, Record: record})
		}
	}
	for _, record := range before.Folders {
		if _, kept := current[record.ID]; !kept {
			changes = append(changes, folderChange{Name: event.FolderDeleted, Record: record})
		}
	}
	return changes
}

func foldersByID(
	a Aggregate,
) (
	byID map[string]FolderRecord,
) {
	byID = make(map[string]FolderRecord, len(a.Folders))
	for _, record := range a.Folders {
		byID[record.ID] = record
	}
	return byID
}
