package retrial

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/step"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type retryDriver struct {
	intents    lookup.RetryIntents
	progress   step.RetryProgress
	folders    lookup.RetryFolders
	extensions lookup.RetryExtensions
	puller     step.RetryPuller
	placer     step.RetryPlacer
}

func NewDriver(
	intents lookup.RetryIntents,
	progress step.RetryProgress,
	folders lookup.RetryFolders,
	extensions lookup.RetryExtensions,
	puller step.RetryPuller,
	placer step.RetryPlacer,
) Driver {
	return &retryDriver{
		intents:    intents,
		progress:   progress,
		folders:    folders,
		extensions: extensions,
		puller:     puller,
		placer:     placer,
	}
}

func (d *retryDriver) Drive(
	ctx context.Context,
	in input.Retry,
	op domainoperation.Operation,
	req request.Request,
) (
	folder string,
	err error,
) {
	run := &retryRun{driver: d, in: in, op: op, req: req}
	folder = req.Folder
	if in.Owner != "" {
		folder, err = run.owner(ctx)
		if err != nil {
			return "", err
		}
	}
	for _, ext := range request.Others(in.Declared, run.req.Footer, in.Owner) {
		if err := run.contributor(ctx, ext); err != nil {
			return "", err
		}
	}
	return folder, nil
}
