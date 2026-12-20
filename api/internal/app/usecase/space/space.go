package space

import (
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
)

func New(
	reader repospace.Reader,
	creator repospace.Creator,
	editor repospace.Editor,
	icons repospace.Icons,
	deleter removal.Deleter,
	deletions reading.Deletions,
	roots creation.Roots,
) Usecase {
	return Usecase{
		Reader:  reading.New(reader, deletions),
		Creator: creation.New(creator, roots),
		Editor:  editing.New(editor),
		Icons:   icon.New(icons),
		Remover: removal.New(deleter),
	}
}
