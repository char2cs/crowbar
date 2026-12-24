package deleted

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ThreadRows interface {
	Remove(
		ctx context.Context,
		owner extension.ID,
		space string,
		key domainfolder.Key,
	) error
}
