package spacecorpus

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

var errPutRefused = errors.New("destination refused the write")

type RecordedSpaces struct {
	Spaces   map[string]space.Space
	Folders  map[string]folder.Folder
	Puts     []string
	FailAt   string
	FailOnce bool
}

func (r *RecordedSpaces) Open(
	context.Context,
	home.Home,
) (
	interface {
		PutSpace(
			ctx context.Context,
			s space.Space,
		) error
		PutFolder(
			ctx context.Context,
			f folder.Folder,
		) error
		Close() error
	},
	error,
) {
	return r, nil
}

func (r *RecordedSpaces) PutSpace(
	_ context.Context,
	s space.Space,
) error {
	r.Puts = append(r.Puts, "space:"+s.ID)
	r.Spaces[s.ID] = s
	return nil
}

func (r *RecordedSpaces) PutFolder(
	_ context.Context,
	f folder.Folder,
) error {
	if r.FailOnce && r.FailAt == f.ID {
		r.FailOnce = false
		return errPutRefused
	}
	r.Puts = append(r.Puts, "folder:"+f.ID)
	r.Folders[f.ID] = f
	return nil
}

func (r *RecordedSpaces) Close() error {
	return nil
}

func NewRecordedSpaces() *RecordedSpaces {
	return &RecordedSpaces{Spaces: map[string]space.Space{}, Folders: map[string]folder.Folder{}}
}
