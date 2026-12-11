package runner

import (
	"context"

	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Hooks interface {
	Handle(
		ctx context.Context,
		req hookaccess.Request,
	) (
		model.HookReplyView,
		error,
	)
}
