package thread

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ThreadMover interface {
	Move(
		ctx context.Context,
		owner domain.ExtensionID,
		id domain.ThreadID,
		folder model.FolderKey,
		prepare string,
		prepareValues json.RawMessage,
	) error
}
