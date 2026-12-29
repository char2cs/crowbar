package inventory

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
)

type ToolServers interface {
	Extensions(
		ctx context.Context,
	) (
		servers []domaintool.Server,
		err error,
	)
	LeftOut(
		ctx context.Context,
		id extension.ID,
		limits []domaintool.Limits,
	) (
		by []domaintool.Limits,
		err error,
	)
}
