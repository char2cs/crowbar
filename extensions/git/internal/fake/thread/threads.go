package thread

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
)

const (
	threadIDPrefix = "thread-"
	missingThread  = "no thread with id "
)

type Threads struct {
	faults     *fault.Faults
	folders    *folder.Folders
	infos      map[string]ThreadInfo
	placements map[string]string
	order      []string
	moves      []ThreadMove
	posts      []ThreadPost
	issued     int
}

func NewThreads(
	faults *fault.Faults,
	folders *folder.Folders,
) *Threads {
	return &Threads{
		faults:     faults,
		folders:    folders,
		infos:      map[string]ThreadInfo{},
		placements: map[string]string{},
	}
}

func (t *Threads) Seed(
	info ThreadInfo,
	folder string,
) {
	if _, known := t.infos[info.ID]; !known {
		t.order = append(t.order, info.ID)
	}
	t.infos[info.ID] = info
	t.placements[info.ID] = folder
}

func (t *Threads) Create(spec ThreadSpec) (
	id string,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsCreate); err != nil {
		return "", err
	}
	t.issued++
	id = fmt.Sprintf("%s%d", threadIDPrefix, t.issued)
	info := ThreadInfo{ID: id, SpaceID: spec.SpaceID, State: "pending"}
	if spec.Prompt != nil {
		info.Title = *spec.Prompt
	}
	if spec.Provider != nil {
		info.Provider = *spec.Provider
	}
	t.Seed(info, spec.Folder)
	return id, nil
}

func (t *Threads) List(folder string) (
	listed []ThreadInfo,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsList); err != nil {
		return nil, err
	}
	for _, id := range t.order {
		if t.placements[id] == folder {
			listed = append(listed, t.resolve(id))
		}
	}
	return listed, nil
}

func (t *Threads) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	if err := t.faults.Trip(fault.CallThreadsMove); err != nil {
		return err
	}
	if _, known := t.infos[id]; !known {
		return fault.NewError(fault.KindNotFound, missingThread+id)
	}
	t.placements[id] = folder
	t.moves = append(t.moves, ThreadMove{ID: id, Folder: folder, Prepare: prepare, PrepareValues: prepareValues})
	return nil
}

func (t *Threads) Get(id string) (
	info ThreadInfo,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsGet); err != nil {
		return ThreadInfo{}, err
	}
	if _, known := t.infos[id]; !known {
		return ThreadInfo{}, fault.NewError(fault.KindNotFound, missingThread+id)
	}
	return t.resolve(id), nil
}

func (t *Threads) Post(
	id string,
	text string,
) error {
	if err := t.faults.Trip(fault.CallThreadsPost); err != nil {
		return err
	}
	if _, known := t.infos[id]; !known {
		return fault.NewError(fault.KindNotFound, missingThread+id)
	}
	t.posts = append(t.posts, ThreadPost{ID: id, Text: text})
	return nil
}

func (t *Threads) Delete(id string) error {
	if err := t.faults.Trip(fault.CallThreadsDelete); err != nil {
		return err
	}
	if _, known := t.infos[id]; !known {
		return fault.NewError(fault.KindNotFound, missingThread+id)
	}
	delete(t.infos, id)
	delete(t.placements, id)
	t.order = slices.DeleteFunc(t.order, func(known string) bool {
		return known == id
	})
	return nil
}

func (t *Threads) Moves() []ThreadMove {
	return slices.Clone(t.moves)
}

func (t *Threads) Posts() []ThreadPost {
	return slices.Clone(t.posts)
}

func (t *Threads) resolve(id string) (info ThreadInfo) {
	info = t.infos[id]
	folder, found := t.folders.Find(info.SpaceID, t.placements[id])
	if found {
		info.FolderID = &folder.ID
	}
	return info
}
