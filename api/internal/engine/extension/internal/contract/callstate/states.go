package callstate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
)

type States struct {
	Call            folderport.FoldersCall
	Creations       folderport.FoldersCreations
	ThreadCreations threadport.ThreadsCreations
	Operation       operationhost.OperationsCall
	Ordinals        interface {
		NextOrdinal(
			ctx context.Context,
		) (
			ordinal int,
		)
	}
}
