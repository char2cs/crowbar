package command

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Extension struct {
	rows   store.Operations
	clock  fact.Clock
	leases leaseKeeper
}

func (e *Extension) Start(
	ctx context.Context,
	_ domainextension.ID,
	space string,
	kind domainoperation.Kind,
	label string,
	folder domainfolder.Key,
	thread domainthread.ID,
	origin event.Origin,
) (
	id string,
	err error,
) {
	started, err := start.Start(ctx, e.rows, e.clock, fact.Spec{
		Kind:    kind,
		Label:   label,
		Subject: fact.Subject{Space: space, Folder: string(folder), Thread: thread},
		Origin:  origin,
	})
	if err != nil {
		return "", err
	}
	return started.ID, nil
}

func (e *Extension) Renew(
	ctx context.Context,
	id string,
) error {
	_, err := lease.Renew(ctx, e.rows, e.clock, id)
	return err
}

func (e *Extension) Hold(
	id string,
) (
	release func(),
) {
	return e.leases.Hold(id)
}

func (e *Extension) Lapse(
	ctx context.Context,
	id string,
	reason string,
) error {
	_, err := e.leases.Lapse(ctx, id, reason)
	return err
}

func (e *Extension) Progress(
	ctx context.Context,
	id string,
	percent *uint8,
	text string,
) error {
	return finish.Report(ctx, e.rows, e.clock, id, domainoperation.Progress{Percent: percent, Text: text})
}

func (e *Extension) SaveState(
	ctx context.Context,
	id string,
	state json.RawMessage,
) error {
	return intent.SaveState(ctx, e.rows, e.clock, id, state)
}

func (e *Extension) Cancelled(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return dismiss.Cancelled(ctx, e.rows, id)
}

func (e *Extension) Succeed(
	ctx context.Context,
	id string,
	text string,
) error {
	_, err := finish.Succeed(ctx, e.rows, e.clock, id, text)
	return err
}

func (e *Extension) Fail(
	ctx context.Context,
	id string,
	reason string,
) error {
	_, err := finish.Fail(ctx, e.rows, e.clock, id, errors.New(reason))
	return err
}

func NewExtension(
	rows store.Operations,
	clock fact.Clock,
	leases leaseKeeper,
) *Extension {
	return &Extension{rows: rows, clock: clock, leases: leases}
}
