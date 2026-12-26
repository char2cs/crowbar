package app

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/app/dependency"

	"github.com/char2cs/crowbar/api/internal/app/flowset"
)

type Container struct {
	Repositories *Repositories
	Flows        *flowset.Flows
	Usecases     Usecases
	Access       Access
	starts       []func(ctx context.Context) error
	report       func(ctx context.Context)
}

func New(
	in Inputs,
) (
	container *Container,
	err error,
) {
	flows := flowset.New(in)
	cases, err := newUsecases(in, flows)
	if err != nil {
		return nil, err
	}
	access, starts, report := newAccess(in, flows)
	return &Container{Repositories: in.Repositories, Flows: flows, Usecases: cases, Access: access, starts: starts, report: report}, nil
}

func (c *Container) Boot(
	ctx context.Context,
) error {
	return c.Flows.Lifecycle.Boot(ctx)
}

func (c *Container) Start(
	ctx context.Context,
) error {
	if err := c.Flows.Lifecycle.Start(ctx); err != nil {
		return err
	}
	for _, start := range c.starts {
		if err := start(ctx); err != nil {
			return fmt.Errorf("app: start access: %w", err)
		}
	}
	return nil
}

func (c *Container) Cancel() {
	c.Flows.Lifecycle.Cancel()
}

func (c *Container) Close(
	ctx context.Context,
) {
	c.Flows.Lifecycle.Close(ctx)
	c.report(ctx)
}

func NewRepositories(
	ctx context.Context,
	adapters adapter.Container,
	clock dependency.Clock,
) (
	repos *Repositories,
	err error,
) {
	return dependency.NewRepositories(ctx, adapters, clock)
}
