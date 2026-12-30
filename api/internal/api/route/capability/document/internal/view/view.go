package view

import (
	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

func Of(ref documentview.Ref) Ref {
	return Ref{Authority: string(ref.Authority), ThreadID: ref.ThreadID, SpaceID: ref.SpaceID, FolderID: ref.FolderID, Path: ref.Path}
}
