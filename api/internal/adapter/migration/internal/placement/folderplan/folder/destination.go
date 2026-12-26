package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Destination interface {
	Open(ctx context.Context, h home.Home) (folderplan.Session, error)
}
