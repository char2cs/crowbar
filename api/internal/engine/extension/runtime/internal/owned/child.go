package owned

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ownedChild struct {
	wit.ProcessChild
	owner *tracker
}

func (child *ownedChild) Drop(ctx context.Context) (err error) {
	child.owner.forget(child)
	return child.ProcessChild.Drop(ctx)
}

func (child *ownedChild) release(ctx context.Context) (err error) {
	return errors.Join(child.Kill(ctx), child.ProcessChild.Drop(ctx))
}
