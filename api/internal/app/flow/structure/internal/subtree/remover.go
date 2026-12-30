package subtree

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Remover interface {
	RemoveWithThreads(
		ctx context.Context,
		owner extension.ID,
		spaceID string,
		key folder.Key,
	) error
	Resume(
		ctx context.Context,
	) error
}
