package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

type offering struct {
	offers   providers.Offers
	choices  providers.Choices
	defaults providers.Level
	gate     providers.Descriptors
	live     discovery.Discovery
	models   interface {
		Forget(id string) error
	}
	runners interface {
		AwaitUnused(ctx context.Context, providerID string) (used bool, err error)
	}
	manifest discovery.ManifestFetch
	slash    slashCatalogs
}

func (o offering) List(
	ctx context.Context,
) (
	[]agent.Provider,
	error,
) {
	return o.offers.Providers(ctx)
}

func (o offering) Models(
	providerID string,
) []string {
	return o.live.Models(providerID)
}

func (o offering) Choices(
	ctx context.Context,
) (
	[]agent.Provider,
	error,
) {
	return o.choices.List(ctx)
}

func (o offering) SetChoices(
	ctx context.Context,
	prefs []agent.ProviderPreference,
) error {
	return o.choices.Replace(ctx, prefs)
}

func (o offering) DefaultPermissionLevel(
	ctx context.Context,
) (
	string,
	error,
) {
	return o.defaults.Get(ctx)
}

func (o offering) SetDefaultPermissionLevel(
	ctx context.Context,
	level string,
) error {
	return o.defaults.Set(ctx, level)
}

func (o offering) ManifestFetch(
	ctx context.Context,
) (
	bool,
	error,
) {
	return o.manifest.Enabled(ctx)
}

func (o offering) EnableManifestFetch(
	ctx context.Context,
) error {
	return o.manifest.Enable(ctx)
}

func (o offering) DisableManifestFetch(
	ctx context.Context,
) error {
	return o.manifest.Disable(ctx)
}

func (o offering) Descriptors(
	ctx context.Context,
) (
	[]descriptor.Report,
	error,
) {
	return o.gate.Reports(ctx)
}

func (o offering) UploadDescriptor(
	ctx context.Context,
	raw []byte,
) (
	string,
	error,
) {
	return o.gate.Install(ctx, raw)
}

func (o offering) RemoveDescriptor(
	ctx context.Context,
	id string,
) error {
	return o.gate.Remove(ctx, id, o.runners.AwaitUnused, o.forget)
}

func (o offering) forget(
	ctx context.Context,
	id string,
) error {
	if err := o.models.Forget(id); err != nil {
		return err
	}
	return o.choices.Forget(ctx, id)
}

func (o offering) SlashCatalog(
	ctx context.Context,
	threadID string,
) (
	slash.Catalog,
	error,
) {
	return o.slash.Of(ctx, threadID)
}
