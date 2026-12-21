package slash

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type slashService struct {
	slash Source
}

func (s *slashService) SlashCatalog(
	ctx context.Context,
	threadID string,
) (
	view model.ProviderSlashCatalogView,
	err error,
) {
	if threadID == "" {
		return model.ProviderSlashCatalogView{}, problem.New(problem.InvalidArgument, "thread id is required")
	}
	catalog, err := s.slash.SlashCatalog(ctx, threadID)
	if err != nil {
		return model.ProviderSlashCatalogView{}, fmt.Errorf("provider: slash catalog: %w", err)
	}
	items := make([]model.ProviderSlashItemView, 0, len(catalog.Items))
	for _, item := range catalog.Items {
		items = append(items, model.ProviderSlashItemView{
			ID:          item.ID,
			Kind:        item.Kind,
			Label:       item.Label,
			Description: item.Description,
			InsertText:  item.InsertText,
			Source:      item.Source,
			Terminal:    item.Terminal,
		})
	}
	return model.ProviderSlashCatalogView{
		ProviderID:   catalog.ProviderID,
		Completeness: catalog.Completeness,
		Items:        items,
		Warnings:     append([]string{}, catalog.Warnings...),
	}, nil
}

func New(
	source Source,
) Slash {
	return &slashService{slash: source}
}
