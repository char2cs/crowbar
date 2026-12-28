package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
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
	Descriptors(
		ctx context.Context,
	) (
		[]descriptor.Report,
		error,
	)
	UploadDescriptor(
		ctx context.Context,
		raw []byte,
	) (
		string,
		error,
	)
	RemoveDescriptor(
		ctx context.Context,
		id string,
	) error
	SlashCatalog(
		ctx context.Context,
		threadID string,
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
		gate:     deps.Gate,
		live:     deps.Live,
		models:   deps.Models,
		runners:  deps.Runners,
		manifest: deps.Manifest,
		slash:    slashCatalogs{records: deps.Records, lookup: deps.Descriptors, prober: deps.Slash},
	}
}
