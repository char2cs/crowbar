package runner

import (
	"context"

	hookaccess "github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
)

type Hooks interface {
	Handle(
		ctx context.Context,
		req hookaccess.Request,
	) (
		hookview.ReplyView,
		error,
	)
}
