package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type NativeViewTransport interface {
	AttachArgv(
		d *spawn.AliasDescriptor,
		tctx template.Ctx,
	) []string
	ForSurface(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx template.Ctx,
		resumeContext string,
		storedSurface string,
	) (
		attachArgv []string,
		err error,
	)
}
