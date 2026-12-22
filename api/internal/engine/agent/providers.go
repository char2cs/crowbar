package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

type Providers struct {
	offers   provider.Offers
	choices  provider.Choices
	defaults provider.Level
	gate     provider.Descriptors
	live     discovery.Discovery
	manifest discovery.ManifestFetch
	slash    slashCatalogs
}

func newProviders(
	stage *graph.Built,
) *Providers {
	return &Providers{
		offers:   stage.Provider.Offers,
		choices:  stage.Provider.Choices,
		defaults: stage.Provider.Defaults,
		gate:     stage.Provider.Gate,
		live:     stage.Discovery.Live,
		manifest: stage.Discovery.Manifest,
		slash:    slashCatalogs{records: stage.Records, lookup: stage.Lookup, prober: stage.Discovery.Slash},
	}
}

func (p *Providers) List(
	ctx context.Context,
) (
	[]agent.Provider,
	error,
) {
	return p.offers.Providers(ctx)
}

func (p *Providers) Models(
	providerID string,
) []string {
	return p.live.Models(providerID)
}

func (p *Providers) Choices(
	ctx context.Context,
) (
	[]agent.Provider,
	error,
) {
	return p.choices.List(ctx)
}

func (p *Providers) SetChoices(
	ctx context.Context,
	prefs []agent.ProviderPreference,
) error {
	return p.choices.Replace(ctx, prefs)
}

func (p *Providers) DefaultPermissionLevel(
	ctx context.Context,
) (
	string,
	error,
) {
	return p.defaults.Get(ctx)
}

func (p *Providers) SetDefaultPermissionLevel(
	ctx context.Context,
	level string,
) error {
	return p.defaults.Set(ctx, level)
}

func (p *Providers) ManifestFetch(
	ctx context.Context,
) (
	bool,
	error,
) {
	return p.manifest.Enabled(ctx)
}

func (p *Providers) EnableManifestFetch(
	ctx context.Context,
) error {
	return p.manifest.Enable(ctx)
}

func (p *Providers) DisableManifestFetch(
	ctx context.Context,
) error {
	return p.manifest.Disable(ctx)
}

func (p *Providers) Descriptors(
	ctx context.Context,
) (
	[]descriptor.Report,
	error,
) {
	return p.gate.Reports(ctx)
}

func (p *Providers) UploadDescriptor(
	ctx context.Context,
	raw []byte,
) (
	string,
	error,
) {
	return p.gate.Install(ctx, raw)
}

func (p *Providers) SlashCatalog(
	ctx context.Context,
	threadID string,
) (
	SlashCatalog,
	error,
) {
	return p.slash.Of(ctx, threadID)
}
