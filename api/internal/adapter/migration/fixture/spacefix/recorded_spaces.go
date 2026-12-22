package spacefix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type recordedSpaces struct {
	Spaces   map[string]space.Space
	Folders  map[string]folder.Folder
	Puts     []string
	FailAt   string
	FailOnce bool
}

func (r *recordedSpaces) Open(
	context.Context,
	home.Home,
) (
	placement.Session,
	error,
) {
	return r, nil
}

func (r *recordedSpaces) PutSpace(
	_ context.Context,
	s space.Space,
) error {
	r.Puts = append(r.Puts, "space:"+s.ID)
	r.Spaces[s.ID] = s
	return nil
}

func (r *recordedSpaces) PutFolder(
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

func (r *recordedSpaces) Close() error {
	return nil
}
