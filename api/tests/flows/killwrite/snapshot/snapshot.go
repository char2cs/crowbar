package snapshot

import (
	"errors"
	"fmt"
	"slices"
)

const (
	BusyKind       = "busy"
	stateAccepted  = "accepted"
	stateRunning   = "running"
	stateDone      = "succeeded"
	stateCancelled = "cancelled"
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
	Folder,
	bool,
) {
	return find(s.Folders, func(candidate Folder) bool { return candidate.ID == id })
}

func (s Snapshot) Thread(
	id string,
) (
	Placement,
	bool,
) {
	return find(s.Threads, func(candidate Placement) bool { return candidate.Thread == id })
}

func (s Snapshot) Extension(
	id string,
) (
	Extension,
	bool,
) {
	return find(s.Extensions, func(candidate Extension) bool { return candidate.ID == id })
}

func (s Snapshot) Record(
	id string,
) (
	Record,
	bool,
) {
	return find(s.Records, func(candidate Record) bool { return candidate.ID == id })
}

func (s Snapshot) OwnedFolder(
	owner string,
) (
	Folder,
	bool,
) {
	return find(s.Folders, func(candidate Folder) bool {
		return candidate.Parent == "" && candidate.Owner == owner && !candidate.Detached
	})
}

func find[T any](
	items []T,
	match func(T) bool,
) (
	found T,
	ok bool,
) {
	index := slices.IndexFunc(items, match)
	if index < 0 {
		return found, false
	}
	return items[index], true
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
	return slices.ContainsFunc(s.Operations, s.inFlight) ||
		slices.ContainsFunc(s.Records, Record.Moving) ||
		slices.ContainsFunc(s.Folders, func(folder Folder) bool { return folder.State.Kind == BusyKind })
}

func (s Snapshot) inFlight(
	operation Operation,
) bool {
	if !operation.Unfinished() {
		return false
	}
	record, found := s.Record(operation.Thread)
	return operation.Kind != kindThreadCreate || !found || !record.Pending()
}

func (s Snapshot) Create(
	thread string,
) (
	Operation,
	bool,
) {
	return find(s.Operations, func(candidate Operation) bool {
		return candidate.Thread == thread && candidate.Kind == kindThreadCreate
	})
}

func (s Snapshot) Provisioned(
	thread string,
) bool {
	return slices.ContainsFunc(s.Operations, func(operation Operation) bool {
		return operation.Thread == thread && operation.Kind == kindThreadCreate && operation.State == stateDone
	})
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
		if folder.State.Kind == BusyKind {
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
