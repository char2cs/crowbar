package runner

import (
	"context"

	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Hooks interface {
	Handle(
		ctx context.Context,
		req hookaccess.Request,
	) (
		agent.HookReply,
		error,
	)
}
