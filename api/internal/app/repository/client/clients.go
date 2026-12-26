package client

import (
	"context"
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/client/internal/store"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type clients struct {
	rows store.Clients
}

func (c clients) FindByKey(
	ctx context.Context,
	id string,
) (
	*domainclient.Client,
	error,
) {
	return c.rows.ByKey(ctx, id)
}

func (c clients) FindByTokenHash(
	ctx context.Context,
	tokenHash string,
) (
	*domainclient.Client,
	error,
) {
	return c.rows.ByTokenHash(ctx, tokenHash)
}

func (c clients) List(
	ctx context.Context,
) (
	clients []domainclient.Client,
	err error,
) {
	return c.rows.All(ctx)
}

func (c clients) Save(
	ctx context.Context,
	client domainclient.Client,
) error {
	return c.rows.Put(ctx, client)
}

func (c clients) Revoke(
	ctx context.Context,
	id string,
	at time.Time,
) error {
	return notFound(command.Revoke(ctx, c.rows, id, at))
}

func (c clients) Touch(
	ctx context.Context,
	id string,
	at time.Time,
) error {
	return notFound(command.Touch(ctx, c.rows, id, at))
}

func notFound(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return ErrNotFound
	}
	return err
}
