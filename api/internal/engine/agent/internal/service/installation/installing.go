package installation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type installing struct {
	deps Deps
}

func New(
	deps Deps,
) Descriptors {
	return installing{deps: deps}
}

func (i installing) Descriptors(
	ctx context.Context,
) (
	[]descriptor.Report,
	error,
) {
	return i.deps.Gate.Reports(ctx)
}

func (i installing) UploadDescriptor(
	ctx context.Context,
	raw []byte,
) (
	string,
	error,
) {
	return i.deps.Gate.Install(ctx, raw)
}

func (i installing) RemoveDescriptor(
	ctx context.Context,
	id string,
) error {
	return i.deps.Gate.Remove(ctx, id, i.deps.Runners.AwaitUnused, i.forget)
}

func (i installing) forget(
	ctx context.Context,
	id string,
) error {
	if err := i.deps.Models.Forget(id); err != nil {
		return err
	}
	return i.deps.Choices.Forget(ctx, id)
}
