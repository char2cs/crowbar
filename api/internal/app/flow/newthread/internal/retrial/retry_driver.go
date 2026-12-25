package retrial

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/step"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type retryDriver struct {
	intents    lookup.RetryIntents
	progress   step.RetryProgress
	folders    lookup.RetryFolders
	extensions lookup.RetryExtensions
	puller     step.RetryPuller
	placer     step.RetryPlacer
	attempts   input.Attempts
}

func NewDriver(
	intents lookup.RetryIntents,
	progress step.RetryProgress,
	folders lookup.RetryFolders,
	extensions lookup.RetryExtensions,
	puller step.RetryPuller,
	placer step.RetryPlacer,
	attempts input.Attempts,
) Driver {
	return &retryDriver{
		intents:    intents,
		progress:   progress,
		folders:    folders,
		extensions: extensions,
		puller:     puller,
		placer:     placer,
		attempts:   attempts,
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
	if err := d.noteSetup(ctx, op, req); err != nil {
		return "", err
	}
	return folder, nil
}

func (d *retryDriver) noteSetup(
	ctx context.Context,
	op domainoperation.Operation,
	req request.Request,
) error {
	if !request.SetupFailed(op) {
		return nil
	}
	snapshot, err := d.folders.Tree(ctx, req.Space)
	if err != nil {
		return fmt.Errorf("newthread: retry %s: read tree: %w", req.ID, err)
	}
	broken := slices.ContainsFunc(snapshot.Tree.Folders(), func(held domainfolder.Folder) bool {
		return held.ForThread() == thread.ID(req.ID) && held.State.Kind == domainfolder.StateFailed
	})
	if broken {
		return nil
	}
	err = d.attempts.During(ctx, req.ID, op.Attempt, func() error {
		_, err := d.progress.Progress(ctx, req.ID, request.SetupItem(domainoperation.Succeeded))
		return err
	})
	if err != nil {
		return fmt.Errorf("newthread: retry %s: record the setup: %w", req.ID, err)
	}
	return nil
}
