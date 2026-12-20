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

type Fake struct {
	faults     *fault.Fake
	folders    *folder.Fake
	infos      map[string]Info
	placements map[string]string
	order      []string
	moves      []Move
	posts      []Post
	issued     int
}

func NewThreads(
	faults *fault.Fake,
	folders *folder.Fake,
) *Fake {
	return &Fake{
		faults:     faults,
		folders:    folders,
		infos:      map[string]Info{},
		placements: map[string]string{},
	}
}

func (t *Fake) Seed(
	info Info,
	folder string,
) {
	if _, known := t.infos[info.ID]; !known {
		t.order = append(t.order, info.ID)
	}
	t.infos[info.ID] = info
	t.placements[info.ID] = folder
}

func (t *Fake) Create(spec Spec) (
	id string,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsCreate); err != nil {
		return "", err
	}
	t.issued++
	id = fmt.Sprintf("%s%d", threadIDPrefix, t.issued)
	info := Info{ID: id, SpaceID: spec.SpaceID, State: "pending"}
	if spec.Prompt != nil {
		info.Title = *spec.Prompt
	}
	if spec.Provider != nil {
		info.Provider = *spec.Provider
	}
	t.Seed(info, spec.Folder)
	return id, nil
}

func (t *Fake) List(folder string) (
	listed []Info,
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

func (t *Fake) Move(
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
	t.moves = append(t.moves, Move{ID: id, Folder: folder, Prepare: prepare, PrepareValues: prepareValues})
	return nil
}

func (t *Fake) Get(id string) (
	info Info,
	err error,
) {
	if err = t.faults.Trip(fault.CallThreadsGet); err != nil {
		return Info{}, err
	}
	if _, known := t.infos[id]; !known {
		return Info{}, fault.NewError(fault.KindNotFound, missingThread+id)
	}
	return t.resolve(id), nil
}

func (t *Fake) Post(
	id string,
	text string,
) error {
	if err := t.faults.Trip(fault.CallThreadsPost); err != nil {
		return err
	}
	if _, known := t.infos[id]; !known {
		return fault.NewError(fault.KindNotFound, missingThread+id)
	}
	t.posts = append(t.posts, Post{ID: id, Text: text})
	return nil
}

func (t *Fake) Delete(id string) error {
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

func (t *Fake) Moves() []Move {
	return slices.Clone(t.moves)
}

func (t *Fake) Posts() []Post {
	return slices.Clone(t.posts)
}

func (t *Fake) resolve(id string) (info Info) {
	info = t.infos[id]
	folder, found := t.folders.Find(info.SpaceID, t.placements[id])
	if found {
		info.FolderID = &folder.ID
	}
	return info
}
