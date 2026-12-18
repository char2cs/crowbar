package space

import (
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/create"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/remove"
)

func New(
	reader repospace.Reader,
	creator repospace.Creator,
	editor repospace.Editor,
	icons repospace.Icons,
	deleter remove.Deleter,
	deletions read.Deletions,
	roots create.Roots,
) (
	reads read.Reader,
	creates create.Creator,
	edits edit.Editor,
	pictures icon.Icons,
	removes remove.Remover,
) {
	return read.New(reader, deletions),
		create.New(creator, roots),
		edit.New(editor),
		icon.New(icons),
		remove.New(deleter)
}
