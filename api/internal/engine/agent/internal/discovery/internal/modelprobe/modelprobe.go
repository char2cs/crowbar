package modelprobe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe/manifestdoc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe/modellist"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
)

func NewProber(
	exec ModelExecutor,
	paths modelshape.Paths,
	fetcher ManifestFetcher,
) Prober {
	mapModels := func(
		rows []any,
		mapping modelshape.ItemMapping,
	) []modelshape.Shape {
		return modellist.MapModels(paths, rows, mapping)
	}
	return Prober{
		Models:    modellist.NewModels(exec, paths),
		Manifests: manifestdoc.NewManifests(paths, fetcher, mapModels),
	}
}
