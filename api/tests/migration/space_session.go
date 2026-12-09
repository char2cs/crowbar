package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type spaceSession struct {
	*Recorder
}

func (s spaceSession) PutSpace(
	_ context.Context,
	sp space.Space,
) error {
	return s.put("space:" + sp.ID)
}

func (s spaceSession) PutFolder(
	_ context.Context,
	f folder.Folder,
) error {
	return s.put("user-folder:" + f.ID)
}
