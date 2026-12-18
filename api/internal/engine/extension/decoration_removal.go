package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func (e *Extension) CloseSpace(
	ctx context.Context,
	space string,
) error {
	return e.decorations.CloseSpace(ctx, space)
}

func (e *Extension) DeleteTarget(
	ctx context.Context,
	space string,
	kind string,
	id string,
) error {
	return e.decorations.DeleteTarget(ctx, space, subject.Target{Kind: subject.TargetKind(kind), ID: id})
}
