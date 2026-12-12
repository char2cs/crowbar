package newthread

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type RetryDriver struct {
	intents    RetryIntents
	progress   RetryProgress
	folders    RetryFolders
	extensions RetryExtensions
	puller     RetryPuller
	placer     RetryPlacer
}

func NewRetryDriver(
	intents RetryIntents,
	progress RetryProgress,
	folders RetryFolders,
	extensions RetryExtensions,
	puller RetryPuller,
	placer RetryPlacer,
) *RetryDriver {
	return &RetryDriver{
		intents:    intents,
		progress:   progress,
		folders:    folders,
		extensions: extensions,
		puller:     puller,
		placer:     placer,
	}
}

func (d *RetryDriver) Drive(
	ctx context.Context,
	in RetryInput,
	op domainoperation.Operation,
	req CreateRequest,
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
	for _, ext := range othersOf(SubmitInput{Owner: in.Owner, Declared: in.Declared}, run.req) {
		if err := run.contributor(ctx, ext); err != nil {
			return "", err
		}
	}
	return folder, nil
}
