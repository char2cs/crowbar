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
) (
	reads reading.Reader,
	creates creation.Creator,
	edits editing.Editor,
	pictures icon.Icons,
	removes removal.Remover,
) {
	return reading.New(reader, deletions),
		creation.New(creator, roots),
		editing.New(editor),
		icon.New(icons),
		removal.New(deleter)
}
