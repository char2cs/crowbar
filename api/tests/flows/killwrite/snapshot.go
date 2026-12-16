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
	ErrLost      = errors.New("killwrite: a write lost something it should have kept")
)

type Snapshot struct {
	Spaces     []string
	Folders    []Folder
	Threads    []Placement
	Operations []Operation
	Extensions []Extension
	Records    []Record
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

func (s Snapshot) Record(
	id string,
) (
	record Record,
	found bool,
) {
	index := slices.IndexFunc(s.Records, func(candidate Record) bool { return candidate.ID == id })
	if index < 0 {
		return Record{}, false
	}
	return s.Records[index], true
}

func (s Snapshot) OwnedFolder(
	owner string,
) (
	folder Folder,
	found bool,
) {
	index := slices.IndexFunc(s.Folders, func(candidate Folder) bool {
		return candidate.Owner == owner && !candidate.Detached
	})
	if index < 0 {
		return Folder{}, false
	}
	return s.Folders[index], true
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
	return slices.ContainsFunc(s.Operations, Operation.Unfinished)
}

func (s Snapshot) Faults() (
	err error,
) {
	err = errors.Join(
		duplicates("folder", keys(s.Folders, func(f Folder) string { return f.ID })),
		duplicates("thread", keys(s.Threads, func(p Placement) string { return p.Thread })),
		duplicates("record", keys(s.Records, func(r Record) string { return r.ID })),
		duplicates("extension", keys(s.Extensions, func(e Extension) string { return e.ID })),
		duplicates("folder key", keys(s.Folders, Folder.ownerKey)),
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
		if operation.Unfinished() {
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

func keys[T any](
	items []T,
	key func(T) string,
) (
	found []string,
) {
	for _, item := range items {
		if value := key(item); value != "" {
			found = append(found, value)
		}
	}
	return found
}
