package view

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

type folderConstraints struct {
	constraints func(
		ctx context.Context,
		owner domain.ExtensionID,
		folder string,
	) (
		rules []constraint.Rule,
		err error,
	)
}

func NewFolderConstraints(
	constraints func(
		ctx context.Context,
		owner domain.ExtensionID,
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
		[]domain.ConstraintRule,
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
	rules []domain.ConstraintRule,
	err error,
) {
	held, err := c.constraints(ctx, domain.ExtensionID(owner), folderKey)
	if err != nil {
		return nil, err
	}
	for _, rule := range held {
		rules = append(rules, domain.ConstraintRule{
			On:     string(rule.On),
			Effect: string(rule.Effect),
			Reason: rule.Reason,
		})
	}
	return rules, nil
}
