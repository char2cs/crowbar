package reconcile

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type RemovedTerminals interface {
	SessionsOfFolder(
		folderID string,
	) []workbench.FolderSession
	Kill(
		ctx context.Context,
		sessionID string,
	) error
}
