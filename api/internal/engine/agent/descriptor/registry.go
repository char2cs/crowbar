package descriptor

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

type Registry struct {
	homeDir string
	icons   *svgicon.Validator
}

func (r *Registry) Get(
	ctx context.Context,
	id string,
	accept func(raw []byte) bool,
) (
	*Descriptor,
	error,
) {
	return r.resolve(ctx, id, accept)
}

func (r *Registry) List(
	ctx context.Context,
	accept func(raw []byte) bool,
) (
	[]*Descriptor,
	error,
) {
	return r.resolveAll(ctx, accept)
}

func (r *Registry) Validate(raw []byte) (
	*Descriptor,
	[]RuleFailure,
) {
	return check(raw)
}

func (r *Registry) Report(raw []byte) Report {
	return conform.Validate(raw, r.icons)
}

func (r *Registry) ValidateAll() (
	[]Report,
	error,
) {
	return conform.ValidateAll(r, r.icons)
}

func (r *Registry) LogAll(ctx context.Context) {
	conform.LogAll(ctx, r, r.icons)
}

func (r *Registry) Conform(
	ctx context.Context,
	factory RuntimeFactory,
	raw []byte,
	opts LiveOptions,
) LiveReport {
	return conform.Conform(ctx, factory, raw, opts, r.icons)
}

func (r *Registry) Sources() (
	[]Source,
	error,
) {
	return listSources(r.homeDir)
}

func (r *Registry) EmbeddedSource(id string) (
	Source,
	bool,
) {
	return embeddedSource(id)
}

func (r *Registry) OverridePath(id string) string {
	return overridePath(r.homeDir, id)
}

func (r *Registry) ModelManifest() []byte {
	data, err := embedded.ReadFile(modelManifestFile)
	if err != nil {
		return nil
	}
	return data
}
