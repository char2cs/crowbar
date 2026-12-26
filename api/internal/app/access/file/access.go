package file

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/port"
)

type Access interface {
	Viewer
	Maker
	Changer
	Start(
		ctx context.Context,
		bus port.Bus,
	) error
}
