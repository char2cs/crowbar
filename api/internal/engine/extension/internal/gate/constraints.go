package gate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

type constraints struct {
	gate  Gate
	store constraintport.ConstraintsStore
}

func NewConstraints(
	through Gate,
	store constraintport.ConstraintsStore,
) constraintport.ConstraintsStore {
	return &constraints{gate: through, store: store}
}

func (c *constraints) Set(
	ctx context.Context,
	owner string,
	folder string,
	rules []constraint.Rule,
) error {
	return c.gate.Write(extension.ID(owner), func() error {
		return c.store.Set(ctx, owner, folder, rules)
	})
}

func (c *constraints) Clear(
	ctx context.Context,
	owner string,
	folder string,
) error {
	return c.gate.Write(extension.ID(owner), func() error {
		return c.store.Clear(ctx, owner, folder)
	})
}
