package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"

	"gorm.io/gorm"

	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

var ErrNotFound = errors.New("repository/client: client not found")

type Clients struct {
	rows adapterstore.ScopedStore[row, string]
}

func New(
	db *gorm.DB,
) (
	clients Clients,
	err error,
) {
	rows, err := gormstore.NewFromDB[row, string](db)
	if err != nil {
		return Clients{}, fmt.Errorf("repository/client: store: %w", err)
	}
	return Clients{rows: rows}, nil
}

func (c Clients) Put(
	ctx context.Context,
	client domainclient.Client,
) error {
	if err := c.rows.Save(ctx, fromClient(client)); err != nil {
		return fmt.Errorf("repository/client: save: %w", err)
	}
	return nil
}

func (c Clients) ByKey(
	ctx context.Context,
	id string,
) (
	client *domainclient.Client,
	err error,
) {
	found, err := c.rows.FindByKey(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("repository/client: find by key: %w", err)
	}
	if found == nil {
		return nil, nil
	}
	mapped := found.toClient()
	return &mapped, nil
}

func (c Clients) ByTokenHash(
	ctx context.Context,
	tokenHash string,
) (
	client *domainclient.Client,
	err error,
) {
	if tokenHash == "" {
		return nil, nil
	}
	matches, err := c.rows.FindWhere(ctx, row{TokenHash: tokenHash})
	if err != nil {
		return nil, fmt.Errorf("repository/client: find by token: %w", err)
	}
	paired := len(matches) > 0 && matches[0].RevokedAt == nil
	if !paired {
		return nil, nil
	}
	mapped := matches[0].toClient()
	return &mapped, nil
}

func (c Clients) All(
	ctx context.Context,
) (
	clients []domainclient.Client,
	err error,
) {
	rows, err := c.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("repository/client: list: %w", err)
	}
	clients = make([]domainclient.Client, 0, len(rows))
	for _, r := range rows {
		clients = append(clients, r.toClient())
	}
	return clients, nil
}

func (c Clients) Update(
	ctx context.Context,
	id string,
	mutate func(client *domainclient.Client),
) error {
	return c.rows.Atomically(ctx, func(tx adapterstore.Tx[row, string]) error {
		return updateRow(ctx, tx, id, mutate)
	})
}

func updateRow(
	ctx context.Context,
	tx adapterstore.Tx[row, string],
	id string,
	mutate func(client *domainclient.Client),
) error {
	found, err := tx.FindByKey(ctx, id)
	if err != nil {
		return fmt.Errorf("repository/client: update: find: %w", err)
	}
	if found == nil {
		return ErrNotFound
	}
	updated := found.toClient()
	mutate(&updated)
	if err := tx.Save(ctx, fromClient(updated)); err != nil {
		return fmt.Errorf("repository/client: update: save: %w", err)
	}
	return nil
}
