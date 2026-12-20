package editing

import (
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
)

func New(
	editor repospace.Editor,
) Editor {
	return &editService{editor: editor}
}
