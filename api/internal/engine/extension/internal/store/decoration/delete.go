package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (s *Store) DeleteTarget(
	ctx context.Context,
	space string,
	target Target,
) error {
	complete := space != "" && target.ID != "" && target.Kind.known()
	if !complete {
		return model.Invalid{Reason: "target is incomplete"}
	}
	return s.removeScope(ctx, Scope{Space: space, Target: target})
}

func (s *Store) CloseSpace(
	ctx context.Context,
	space string,
) error {
	if space == "" {
		return model.Invalid{Reason: "space is empty"}
	}
	return s.removeScope(ctx, Scope{Space: space, Target: Target{Kind: TargetFile}})
}

func (s *Store) DeleteExtension(
	ctx context.Context,
	owner extension.ID,
) error {
	if owner == "" {
		return model.Invalid{Reason: "owner is empty"}
	}
	return s.removeScope(ctx, Scope{Owner: owner})
}
