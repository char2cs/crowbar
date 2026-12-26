package space

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
)

type Usecase struct {
	Reader  reading.Reader
	Creator creation.Creator
	Editor  editing.Editor
	Icons   icon.Icon
	Remover removal.Remover
}
