package app

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flowset"
)

type Container struct {
	Repositories *Repositories
	Flows        *flowset.Flows
	Usecases     Usecases
	Access       Access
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
	return &Container{Repositories: in.Repositories, Flows: flows, Usecases: cases, Access: newAccess(in, flows)}, nil
}

func (c *Container) Boot(
	ctx context.Context,
) error {
	return c.Flows.Boot(ctx)
}

func (c *Container) Start(
	ctx context.Context,
) error {
	return c.Flows.Start(ctx)
}

func (c *Container) Close() {
	c.Flows.Close()
}
