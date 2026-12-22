package app

import (
	"context"
	"fmt"
)

type Container struct {
	Repositories *Repositories
	Flows        *Flows
	Usecases     Usecases
	Access       Access

	inputs Inputs
}

func New(
	in Inputs,
) (
	container *Container,
	err error,
) {
	flows := newFlows(in)
	cases, err := newUsecases(in, flows)
	if err != nil {
		return nil, err
	}
	return &Container{Repositories: in.Repositories, Flows: flows, Usecases: cases, Access: newAccess(in, flows.Reconcile.Removals), inputs: in}, nil
}

func (c *Container) Boot(
	ctx context.Context,
) error {
	if err := c.Flows.Reconcile.Boot.Run(ctx); err != nil {
		return fmt.Errorf("app: boot: %w", err)
	}
	if err := c.Flows.Extension.life.Sync.Reconcile(ctx); err != nil {
		return fmt.Errorf("app: boot: extensions: %w", err)
	}
	return nil
}

func (c *Container) Start(
	ctx context.Context,
) error {
	return c.Flows.start(ctx, c.inputs)
}

func (c *Container) Close() {
	c.Flows.close()
}
