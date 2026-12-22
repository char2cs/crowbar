package provisioning

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

const firstAttempt = 1

type provision struct {
	roster Roster
	submit Submit
	start  Start
	failer Failer
}

func New(
	roster Roster,
	submit Submit,
	start Start,
	failer Failer,
) Provisioner {
	return &provision{roster: roster, submit: submit, start: start, failer: failer}
}

func (p *provision) Run(
	ctx context.Context,
	req request.Request,
) error {
	who, err := p.roster.Of(ctx, req.Space, req.Folder)
	if err != nil {
		cause := fmt.Errorf("newthread: provision %s: %w", req.ID, err)
		return errors.Join(cause, p.failer.Run(ctx, req.ID, cause))
	}
	outcome, err := p.submit.Run(ctx, input.Submission{
		Request:  req,
		Owner:    who.Owner,
		OwnerKey: who.OwnerKey,
		Declared: who.Declared,
		Attempt:  firstAttempt,
	})
	if err != nil {
		return err
	}
	if _, err = p.start.Run(ctx, input.Launch{Space: req.Space, Thread: req.ID, Folder: outcome.Folder}); err != nil {
		return fmt.Errorf("newthread: provision %s: %w", req.ID, err)
	}
	return nil
}
