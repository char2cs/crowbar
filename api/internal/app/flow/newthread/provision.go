package newthread

import (
	"context"
	"errors"
	"fmt"
)

const firstAttempt = 1

type Provision struct {
	roster ProvisionRoster
	submit ProvisionSubmit
	start  ProvisionStart
	failer ProvisionFailer
}

func NewProvision(
	roster ProvisionRoster,
	submit ProvisionSubmit,
	start ProvisionStart,
	failer ProvisionFailer,
) *Provision {
	return &Provision{roster: roster, submit: submit, start: start, failer: failer}
}

func (p *Provision) Run(
	ctx context.Context,
	req CreateRequest,
) error {
	who, err := p.roster.Of(ctx, req.Space, req.Folder)
	if err != nil {
		cause := fmt.Errorf("newthread: provision %s: %w", req.ID, err)
		return errors.Join(cause, p.failer.Run(ctx, req.ID, cause))
	}
	outcome, err := p.submit.Run(ctx, SubmitInput{
		Request:  req,
		Owner:    who.Owner,
		OwnerKey: who.OwnerKey,
		Declared: who.Declared,
		Attempt:  firstAttempt,
	})
	if err != nil {
		return err
	}
	if _, err = p.start.Run(ctx, StartInput{Space: req.Space, Thread: req.ID, Folder: outcome.Folder}); err != nil {
		return fmt.Errorf("newthread: provision %s: %w", req.ID, err)
	}
	return nil
}
