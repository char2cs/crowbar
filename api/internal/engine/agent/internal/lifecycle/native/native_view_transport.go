package native

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type ViewTransport interface {
	AttachArgv(
		d *spawn.AliasDescriptor,
		tctx model.TemplateCtx,
	) []string
	ForSurface(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx model.TemplateCtx,
		resumeContext string,
		storedSurface string,
	) (
		attachArgv []string,
		err error,
	)
}
