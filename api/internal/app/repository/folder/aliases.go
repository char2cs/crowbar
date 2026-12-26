package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/migrate"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

type (
	Upsert   = owner.Upsert
	Spec     = owner.Spec
	Imported = migrate.Imported
	Roots    = spot.Roots
)

var (
	ErrUnknownFolder = store.ErrUnknownFolder
	ErrUnknownThread = store.ErrUnknownThread
)
