package port

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ThreadMover interface {
	Move(
		ctx context.Context,
		owner extension.ID,
		id thread.ID,
		folder model.FolderKey,
		prepare string,
		prepareValues json.RawMessage,
	) error
}
