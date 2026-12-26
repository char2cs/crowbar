package manifestdoc

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type manifestProbing struct {
	paths     modelshape.Paths
	fetcher   ManifestFetcher
	mapModels func(rows []any, mapping modelshape.ItemMapping) []modelshape.Shape
}

func NewManifests(
	paths modelshape.Paths,
	fetcher ManifestFetcher,
	mapModels func(rows []any, mapping modelshape.ItemMapping) []modelshape.Shape,
) Manifests {
	return &manifestProbing{paths: paths, fetcher: fetcher, mapModels: mapModels}
}

func (p *manifestProbing) ProbeManifest(
	ctx context.Context,
	d *descriptor.Descriptor,
	embedded []byte,
	homeDir string,
	policy manifest.Policy,
) (
	[]modelshape.Shape,
	error,
) {
	if !declaresManifest(d) {
		return nil, probe.ErrUnsupported
	}
	best, ok := manifest.Parse(embedded)
	if !ok {
		return nil, probe.ErrMalformedOutput
	}
	man := d.Model.Manifest
	cachePath, disk := readManifestCache(homeDir, man.URL)
	if disk != nil && disk.UpdatedAt().After(best.UpdatedAt()) {
		best = *disk
	}
	if policy == manifest.FetchOn {
		timeout := time.Duration(man.EffectiveTimeoutMS()) * time.Millisecond
		best = p.mergeFetchedManifest(ctx, man.URL, timeout, cachePath, best, disk)
	}
	return p.MapManifestDoc(best, d), nil
}

func declaresManifest(d *descriptor.Descriptor) bool {
	return d != nil && d.Model != nil && d.Model.Manifest != nil
}

func (p *manifestProbing) mergeFetchedManifest(
	ctx context.Context,
	url string,
	timeout time.Duration,
	cachePath string,
	best manifest.Doc,
	disk *manifest.Doc,
) manifest.Doc {
	fetchCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := p.fetcher.Fetch(fetchCtx, url)
	if err != nil {
		return best
	}
	doc, ok := manifest.Parse(raw)
	if !ok {
		return best
	}
	if doc.UpdatedAt().After(best.UpdatedAt()) {
		best = doc
	}
	if worthCaching(doc, cachePath, disk) {
		saveManifestCache(cachePath, raw)
	}
	return best
}

func (p *manifestProbing) MapManifestDoc(
	doc manifest.Doc,
	d *descriptor.Descriptor,
) []modelshape.Shape {
	man := d.Model.Manifest
	mapping := modelshape.ItemMapping{
		Item: modelshape.ItemShape{
			Each:          man.Item.Each,
			ID:            man.Item.ID,
			Label:         man.Item.Label,
			Efforts:       man.Item.Efforts,
			DefaultEffort: man.Item.DefaultEffort,
		},
	}
	if m := man.KeepWhen; m != nil {
		mapping.KeepWhen = &modelshape.FieldMatch{Field: m.Field, Equals: m.Equals}
	}
	rows := p.paths.Select([]any{doc.Root()}, man.ItemsPath)
	return p.mapModels(rows, mapping)
}
