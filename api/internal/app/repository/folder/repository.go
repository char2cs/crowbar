package folder

import (
	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

type Repository struct {
	*command.Writer
	rows  store.Store
	blobs *blob.Store
}
