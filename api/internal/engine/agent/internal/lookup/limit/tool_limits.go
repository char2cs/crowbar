package limit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/tool"
)

type ToolLimits interface {
	List(
		ctx context.Context,
	) (
		limits []tool.Limits,
		err error,
	)
}
