package operation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type ExtensionOperations struct {
	rows  store.Operations
	clock Clock
}

func NewExtensionOperations(
	ctx context.Context,
	db *gorm.DB,
	clock Clock,
) (
	extension *ExtensionOperations,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: extension operations: %w", err)
	}
	return &ExtensionOperations{rows: rows, clock: clock}, nil
}

func (e *ExtensionOperations) Start(
	ctx context.Context,
	_ extension.ID,
	space string,
	kind domainoperation.Kind,
	label string,
	folder domainfolder.Key,
	thread thread.ID,
	origin origin.Origin,
) (
	id string,
	err error,
) {
	started, err := command.Start(ctx, e.rows, e.clock, Spec{
		Kind:    kind,
		Label:   label,
		Subject: Subject{Space: space, Folder: string(folder), Thread: thread},
		Origin:  origin,
	})
	if err != nil {
		return "", err
	}
	return started.ID, nil
}

func (e *ExtensionOperations) Renew(
	ctx context.Context,
	id string,
) error {
	_, err := command.Renew(ctx, e.rows, e.clock, id)
	return err
}

func (e *ExtensionOperations) SaveState(
	ctx context.Context,
	id string,
	state json.RawMessage,
) error {
	return command.SaveState(ctx, e.rows, e.clock, id, state)
}

func (e *ExtensionOperations) Cancelled(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return command.Cancelled(ctx, e.rows, id)
}

func (e *ExtensionOperations) Succeed(
	ctx context.Context,
	id string,
	text string,
) error {
	_, err := command.Succeed(ctx, e.rows, e.clock, id, text)
	return err
}

func (e *ExtensionOperations) Fail(
	ctx context.Context,
	id string,
	reason string,
) error {
	_, err := command.Fail(ctx, e.rows, e.clock, id, errors.New(reason))
	return err
}
