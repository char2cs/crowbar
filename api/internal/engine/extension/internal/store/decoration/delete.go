package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (s *Store) DeleteTarget(
	ctx context.Context,
	space string,
	target Target,
) error {
	return s.removeScope(ctx, Scope{Space: space, Target: target})
}

func (s *Store) CloseSpace(
	ctx context.Context,
	space string,
) error {
	return s.removeScope(ctx, Scope{Space: space, Target: Target{Kind: TargetFile}})
}

func (s *Store) DeleteExtension(
	ctx context.Context,
	owner domain.ExtensionID,
) error {
	return s.removeScope(ctx, Scope{Owner: owner})
}
