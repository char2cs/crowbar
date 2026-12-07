package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

const firstRev uint64 = 1

type Folder struct {
	ID       string
	Space    string
	Parent   string
	Order    int
	OwnerKey string
	Path     string
	Style    Style
	State    State
	Detached bool
	Rev      uint64

	owner     Owner
	forThread domain.ThreadID
}

func New(
	id string,
	space string,
	owner Owner,
	ownerKey string,
) (
	folder Folder,
	err error,
) {
	if id == "" || space == "" {
		return Folder{}, invalid("new", "a folder needs an id and a space")
	}
	if !owner.IsUser() && ownerKey == "" {
		return Folder{}, invalid("new "+id, "an owned folder needs its owner's key")
	}
	return Folder{ID: id, Space: space, OwnerKey: ownerKey, State: Ready(), owner: owner}, nil
}

func Restore(
	fields Folder,
	owner Owner,
	forThread domain.ThreadID,
) Folder {
	fields.owner = owner
	fields.forThread = forThread
	return fields
}

func (f Folder) Owner() Owner {
	return f.owner
}

func (f Folder) ForThread() domain.ThreadID {
	return f.forThread
}

func (f Folder) placedLike(
	other Folder,
) bool {
	return f.Parent == other.Parent && f.Order == other.Order
}
