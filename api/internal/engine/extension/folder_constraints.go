package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type FolderConstraints struct {
	extension *Extension
}

func NewFolderConstraints(
	extension *Extension,
) *FolderConstraints {
	return &FolderConstraints{extension: extension}
}

func (c *FolderConstraints) Constraints(
	ctx context.Context,
	owner string,
	folderKey string,
) (
	rules []domain.ConstraintRule,
	err error,
) {
	held, err := c.extension.Constraints(ctx, domain.ExtensionID(owner), folderKey)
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
