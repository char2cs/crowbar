package slash

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type slashService struct {
	slash Source
}

func (s *slashService) SlashCatalog(
	ctx context.Context,
	threadID string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	if threadID == "" {
		return providerview.SlashCatalogView{}, problem.New(problem.InvalidArgument, "thread id is required")
	}
	catalog, err := s.slash.SlashCatalog(ctx, threadID)
	if err != nil {
		return providerview.SlashCatalogView{}, fmt.Errorf("provider: slash catalog: %w", err)
	}
	items := make([]providerview.SlashItemView, 0, len(catalog.Items))
	for _, item := range catalog.Items {
		items = append(items, providerview.SlashItemView{
			ID:          item.ID,
			Kind:        item.Kind,
			Label:       item.Label,
			Description: item.Description,
			InsertText:  item.InsertText,
			Source:      item.Source,
			Terminal:    item.Terminal,
		})
	}
	return providerview.SlashCatalogView{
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
