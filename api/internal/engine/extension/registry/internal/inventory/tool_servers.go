package inventory

import (
	"context"

	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
)

type ToolServers interface {
	Extensions(
		ctx context.Context,
	) (
		servers []domaintool.Server,
		err error,
	)
}
