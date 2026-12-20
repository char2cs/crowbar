package view

import (
	"context"

	domainconstraint "github.com/char2cs/crowbar/api/internal/domain/constraint"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

type folderConstraints struct {
	constraints func(
		ctx context.Context,
		owner extension.ID,
		folder string,
	) (
		rules []constraint.Rule,
		err error,
	)
}

func NewFolderConstraints(
	constraints func(
		ctx context.Context,
		owner extension.ID,
		folder string,
	) (
		rules []constraint.Rule,
		err error,
	),
) interface {
	Constraints(
		ctx context.Context,
		owner string,
		folderKey string,
	) (
		[]domainconstraint.Rule,
		error,
	)
} {
	return &folderConstraints{constraints: constraints}
}

func (c *folderConstraints) Constraints(
	ctx context.Context,
	owner string,
	folderKey string,
) (
	rules []domainconstraint.Rule,
	err error,
) {
	held, err := c.constraints(ctx, extension.ID(owner), folderKey)
	if err != nil {
		return nil, err
	}
	for _, rule := range held {
		rules = append(rules, domainconstraint.Rule{
			On:     string(rule.On),
			Effect: string(rule.Effect),
			Reason: rule.Reason,
		})
	}
	return rules, nil
}
