package slash

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type slashService struct {
	slash  Source
	places Places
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
	return viewOf(catalog), nil
}

func (s *slashService) SpaceCatalog(
	ctx context.Context,
	spaceID string,
	providerID string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	return s.placeCatalog(ctx, s.places.SpacePlace, spaceID, providerID)
}

func (s *slashService) CheckoutCatalog(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	return s.placeCatalog(ctx, s.places.Place, threadID, providerID)
}

func (s *slashService) placeCatalog(
	ctx context.Context,
	resolve func(context.Context, string) (folderplace.Place, error),
	id string,
	providerID string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	if providerID == "" {
		return providerview.SlashCatalogView{}, problem.New(problem.InvalidArgument, "provider id is required")
	}
	place, err := resolve(ctx, id)
	if err != nil {
		return providerview.SlashCatalogView{}, fmt.Errorf("provider: slash catalog: place %s: %w", id, err)
	}
	catalog, err := s.slash.PlaceSlashCatalog(ctx, providerID, place.Root)
	if err != nil {
		return providerview.SlashCatalogView{}, fmt.Errorf("provider: slash catalog: %w", err)
	}
	return viewOf(catalog), nil
}

func viewOf(
	catalog agent.SlashCatalog,
) providerview.SlashCatalogView {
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
	}
}

func New(
	source Source,
	places Places,
) Slash {
	return &slashService{slash: source, places: places}
}
