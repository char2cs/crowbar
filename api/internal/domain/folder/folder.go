package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const FirstRev uint64 = 1

type Folder struct {
	ID       string
	Space    string
	Parent   string
	Order    int
	OwnerKey string
	Path     string
	Style    style.Style
	State    State
	Detached bool
	Rev      uint64
	Options  option.Options
	Removing bool

	owner     Owner
	forThread thread.ID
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
		return Folder{}, row.Invalid("new", "a folder needs an id and a space")
	}
	if !owner.IsUser() && ownerKey == "" {
		return Folder{}, row.Invalid("new "+id, "an owned folder needs its owner's key")
	}
	return Folder{ID: id, Space: space, OwnerKey: ownerKey, State: Ready(), owner: owner}, nil
}

func Restore(
	fields Folder,
	owner Owner,
	forThread thread.ID,
) Folder {
	fields.owner = owner
	fields.forThread = forThread
	return fields
}

func (f Folder) Owner() Owner {
	return f.owner
}

func (f Folder) ForThread() thread.ID {
	return f.forThread
}

func (f Folder) PlacedLike(
	other Folder,
) bool {
	return f.Parent == other.Parent && f.Order == other.Order
}
