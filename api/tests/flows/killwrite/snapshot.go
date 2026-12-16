package killwrite

import (
	"errors"
	"fmt"
	"slices"
)

const (
	busyKind      = "busy"
	stateAccepted = "accepted"
	stateRunning  = "running"
)

var (
	ErrDuplicate = errors.New("killwrite: an entity appears more than once")
	ErrBusy      = errors.New("killwrite: a folder is left busy")
	ErrOrphan    = errors.New("killwrite: a thread sits in a folder that does not exist")
	ErrStuck     = errors.New("killwrite: an operation is left unfinished")
)

type Snapshot struct {
	Spaces     []string
	Folders    []Folder
	Threads    []Placement
	Operations []Operation
	Extensions []Extension
}

func (s Snapshot) HasSpace(
	id string,
) bool {
	return slices.Contains(s.Spaces, id)
}

func (s Snapshot) Folder(
	id string,
) (
	folder Folder,
	found bool,
) {
	index := slices.IndexFunc(s.Folders, func(candidate Folder) bool { return candidate.ID == id })
	if index < 0 {
		return Folder{}, false
	}
	return s.Folders[index], true
}

func (s Snapshot) Thread(
	id string,
) (
	placement Placement,
	found bool,
) {
	index := slices.IndexFunc(s.Threads, func(candidate Placement) bool { return candidate.Thread == id })
	if index < 0 {
		return Placement{}, false
	}
	return s.Threads[index], true
}

func (s Snapshot) Extension(
	id string,
) (
	extension Extension,
	found bool,
) {
	index := slices.IndexFunc(s.Extensions, func(candidate Extension) bool { return candidate.ID == id })
	if index < 0 {
		return Extension{}, false
	}
	return s.Extensions[index], true
}

func (s Snapshot) OwnedFolders(
	owner string,
) (
	count int,
) {
	for _, folder := range s.Folders {
		if folder.Owner == owner && !folder.Detached {
			count++
		}
	}
	return count
}

func (s Snapshot) Open() (
	open bool,
) {
	return slices.ContainsFunc(s.Operations, func(operation Operation) bool {
		return operation.State == stateAccepted || operation.State == stateRunning
	})
}

func (s Snapshot) Faults() (
	err error,
) {
	err = errors.Join(
		duplicates("folder", folderIDs(s.Folders)),
		duplicates("thread", threadIDs(s.Threads)),
		duplicates("extension", extensionIDs(s.Extensions)),
		duplicates("folder key", ownerKeys(s.Folders)),
	)
	for _, folder := range s.Folders {
		if folder.State.Kind == busyKind {
			err = errors.Join(err, fmt.Errorf("folder %s: %w", folder.ID, ErrBusy))
		}
	}
	for _, placement := range s.Threads {
		if _, found := s.Folder(placement.Folder); placement.Folder != "" && !found {
			err = errors.Join(err, fmt.Errorf("thread %s in folder %s: %w", placement.Thread, placement.Folder, ErrOrphan))
		}
	}
	for _, operation := range s.Operations {
		if operation.State == stateAccepted || operation.State == stateRunning {
			err = errors.Join(err, fmt.Errorf("operation %s %s: %w", operation.Kind, operation.ID, ErrStuck))
		}
	}
	return err
}

func duplicates(
	label string,
	ids []string,
) (
	err error,
) {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			err = errors.Join(err, fmt.Errorf("%s %s: %w", label, id, ErrDuplicate))
		}
		seen[id] = true
	}
	return err
}

func folderIDs(
	folders []Folder,
) (
	ids []string,
) {
	for _, folder := range folders {
		ids = append(ids, folder.ID)
	}
	return ids
}

func threadIDs(
	placements []Placement,
) (
	ids []string,
) {
	for _, placement := range placements {
		ids = append(ids, placement.Thread)
	}
	return ids
}

func extensionIDs(
	extensions []Extension,
) (
	ids []string,
) {
	for _, extension := range extensions {
		ids = append(ids, extension.ID)
	}
	return ids
}

func ownerKeys(
	folders []Folder,
) (
	keys []string,
) {
	for _, folder := range folders {
		if folder.OwnerKey != "" && !folder.Detached {
			keys = append(keys, folder.Owner+"/"+folder.OwnerKey)
		}
	}
	return keys
}
