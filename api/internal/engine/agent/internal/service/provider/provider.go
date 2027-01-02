package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
)

type Provider interface {
	List(
		ctx context.Context,
	) (
		[]agent.Provider,
		error,
	)
	Models(
		providerID string,
	) []string
	Choices(
		ctx context.Context,
	) (
		[]agent.Provider,
		error,
	)
	SetChoices(
		ctx context.Context,
		prefs []agent.ProviderPreference,
	) error
	DefaultPermissionLevel(
		ctx context.Context,
	) (
		string,
		error,
	)
	SetDefaultPermissionLevel(
		ctx context.Context,
		level string,
	) error
	ManifestFetch(
		ctx context.Context,
	) (
		bool,
		error,
	)
	EnableManifestFetch(
		ctx context.Context,
	) error
	DisableManifestFetch(
		ctx context.Context,
	) error
	SlashCatalog(
		ctx context.Context,
		threadID string,
	) (
		slash.Catalog,
		error,
	)
	PlaceSlashCatalog(
		ctx context.Context,
		providerID string,
		root string,
	) (
		slash.Catalog,
		error,
	)
}

func New(
	deps Deps,
) Provider {
	return offering{
		offers:   deps.Offers,
		choices:  deps.Choices,
		defaults: deps.Defaults,
		live:     deps.Live,
		manifest: deps.Manifest,
		slash:    slashCatalogs{records: deps.Records, lookup: deps.Descriptors, prober: deps.Slash},
	}
}
