package view

import (
	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

func Of(ref access.Ref) Ref {
	return Ref{Authority: string(ref.Authority), ThreadID: ref.ThreadID, Path: ref.Path}
}
