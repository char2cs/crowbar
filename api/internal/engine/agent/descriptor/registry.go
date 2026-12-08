package descriptor

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

type Registry struct {
	homeDir string
}

func New(homeDir string) *Registry {
	return &Registry{homeDir: homeDir}
}

func (r *Registry) Get(
	ctx context.Context,
	id string,
	accept func(raw []byte) bool,
) (
	*Descriptor,
	error,
) {
	return resolve(ctx, r.homeDir, id, accept)
}

func (r *Registry) List(
	ctx context.Context,
	accept func(raw []byte) bool,
) (
	[]*Descriptor,
	error,
) {
	return resolveAll(ctx, r.homeDir, accept)
}

func (r *Registry) Validate(raw []byte) (
	*Descriptor,
	[]RuleFailure,
) {
	return check(raw)
}

func (r *Registry) ValidateAll() (
	[]Report,
	error,
) {
	return conform.ValidateAll(r, r.homeDir)
}

func (r *Registry) Conform(
	ctx context.Context,
	factory RuntimeFactory,
	raw []byte,
	opts LiveOptions,
) LiveReport {
	return conform.Conform(ctx, factory, raw, opts)
}

func (r *Registry) Sources(homeDir string) (
	[]Source,
	error,
) {
	return listSources(homeDir)
}

func (r *Registry) SourceFor(
	homeDir string,
	id string,
) (
	Source,
	bool,
) {
	return sourceFor(homeDir, id)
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
