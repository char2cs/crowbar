package view

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
)

type folderConstraints struct {
	view read.View
}

func NewFolderConstraints(
	view read.View,
) interface {
	Constraints(
		ctx context.Context,
		owner string,
		folderKey string,
	) (
		[]ignore.Rule,
		error,
	)
} {
	return &folderConstraints{view: view}
}

func (c *folderConstraints) Constraints(
	ctx context.Context,
	owner string,
	folderKey string,
) (
	rules []ignore.Rule,
	err error,
) {
	held, err := c.view.Constraints(ctx, extension.ID(owner), folderKey)
	if err != nil {
		return nil, err
	}
	for _, rule := range held {
		rules = append(rules, ignore.Rule{
			On:     string(rule.On),
			Effect: string(rule.Effect),
			Reason: rule.Reason,
		})
	}
	return rules, nil
}
