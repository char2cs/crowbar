package wacogo

import (
	"context"
	"errors"
)

type ownedChild struct {
	ProcessChild
	owner *handleSet
}

func (child *ownedChild) Drop(ctx context.Context) (err error) {
	child.owner.forget(child)
	return child.ProcessChild.Drop(ctx)
}

func (child *ownedChild) release(ctx context.Context) (err error) {
	return errors.Join(child.Kill(ctx), child.ProcessChild.Drop(ctx))
}
