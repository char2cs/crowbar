package space

import (
	"strings"

	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrIDEmpty         = problem.New(problem.InvalidArgument, "space id is empty")
	ErrNameEmpty       = problem.New(problem.InvalidArgument, "space name is empty")
	ErrRootNotAbsolute = problem.New(problem.InvalidArgument, "space root must be an absolute path")
	ErrFolderNotFound  = problem.New(problem.NotFound, "folder does not exist")
)

func New(
	reader repospace.Reader,
	creator repospace.Creator,
	editor repospace.Editor,
	icons repospace.Icons,
	deleter Deleter,
	deletions Deletions,
	roots Roots,
) (
	reads Reader,
	creates Creator,
	edits Editor,
	pictures Icons,
	removes Remover,
) {
	held := &usecase{
		reader:    reader,
		creator:   creator,
		editor:    editor,
		icons:     icons,
		deleter:   deleter,
		deletions: deletions,
		roots:     roots,
	}
	return held, held, held, held, held
}

func requireID(
	id string,
) error {
	if strings.TrimSpace(id) == "" {
		return ErrIDEmpty
	}
	return nil
}

func requireName(
	name string,
) (
	trimmed string,
	err error,
) {
	trimmed = strings.TrimSpace(name)
	if trimmed == "" {
		return "", ErrNameEmpty
	}
	return trimmed, nil
}
