package provisioning

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
)

const firstAttempt = input.FirstAttempt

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
	if err := p.attempt(ctx, req); err != nil {
		failure := p.failer.Run(ctx, req.ID, firstAttempt, err)
		return errors.Join(fmt.Errorf("newthread: provision %s: %w", req.ID, err), failure)
	}
	return nil
}

func (p *provision) attempt(
	ctx context.Context,
	req request.Request,
) error {
	who, err := p.roster.Of(ctx, req.Space, req.Folder)
	if err != nil {
		return err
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
	_, err = p.start.Run(ctx, input.Launch{Space: req.Space, Thread: req.ID, Folder: outcome.Folder, Attempt: firstAttempt})
	return err
}
