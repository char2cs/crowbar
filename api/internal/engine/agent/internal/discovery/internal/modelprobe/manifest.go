package modelprobe

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	manifestCacheSubdir = "model-manifest-cache"
	manifestKeyBytes    = 8
	CacheDirMode        = 0o700
	CacheFileMode       = 0o600
)

func (p *ModelProber) ProbeManifest(
	ctx context.Context,
	d *descriptor.Descriptor,
	embedded []byte,
	homeDir string,
	policy ManifestPolicy,
) (
	[]modelshape.Model,
	error,
) {
	if !DeclaresManifest(d) {
		return nil, probecmd.ErrUnsupported
	}
	best, ok := ParseManifestDoc(embedded)
	if !ok {
		return nil, probecmd.ErrMalformedOutput
	}
	man := d.Model.Manifest
	cachePath, disk := readManifestCache(homeDir, man.URL)
	if disk != nil && disk.updatedAt.After(best.updatedAt) {
		best = *disk
	}
	if policy == ManifestFetchOn {
		timeout := time.Duration(man.EffectiveTimeoutMS()) * time.Millisecond
		best = p.mergeFetchedManifest(ctx, man.URL, timeout, cachePath, best, disk)
	}
	return p.MapManifestDoc(best, d), nil
}

func DeclaresManifest(d *descriptor.Descriptor) bool {
	return d != nil && d.Model != nil && d.Model.Manifest != nil
}

func (p *ModelProber) mergeFetchedManifest(
	ctx context.Context,
	url string,
	timeout time.Duration,
	cachePath string,
	best manifestDoc,
	disk *manifestDoc,
) manifestDoc {
	fetchCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := p.fetcher.Fetch(fetchCtx, url)
	if err != nil {
		return best
	}
	doc, ok := ParseManifestDoc(raw)
	if !ok {
		return best
	}
	if doc.updatedAt.After(best.updatedAt) {
		best = doc
	}
	if worthCaching(doc, cachePath, disk) {
		saveManifestCache(cachePath, raw)
	}
	return best
}

func worthCaching(
	doc manifestDoc,
	cachePath string,
	disk *manifestDoc,
) bool {
	if cachePath == "" {
		return false
	}
	return disk == nil || !doc.updatedAt.Before(disk.updatedAt)
}

func (p *ModelProber) MapManifestDoc(
	doc manifestDoc,
	d *descriptor.Descriptor,
) []modelshape.Model {
	man := d.Model.Manifest
	mapping := modelshape.ModelItemMapping{
		Item: modelshape.ModelItemShape{
			Each:          man.Item.Each,
			ID:            man.Item.ID,
			Label:         man.Item.Label,
			Efforts:       man.Item.Efforts,
			DefaultEffort: man.Item.DefaultEffort,
		},
	}
	if m := man.KeepWhen; m != nil {
		mapping.KeepWhen = &modelshape.ModelFieldMatch{Field: m.Field, Equals: m.Equals}
	}
	rows := p.paths.Select([]any{doc.root}, man.ItemsPath)
	return p.mapModels(rows, mapping)
}

func readManifestCache(
	homeDir string,
	url string,
) (
	path string,
	doc *manifestDoc,
) {
	if homeDir == "" {
		return "", nil
	}
	path = manifestCachePath(homeDir, url)
	cached, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return path, nil
	}
	parsed, ok := ParseManifestDoc(cached)
	if !ok {
		return path, nil
	}
	return path, &parsed
}

func manifestCachePath(
	homeDir string,
	url string,
) string {
	sum := sha256.Sum256([]byte(url))
	name := hex.EncodeToString(sum[:manifestKeyBytes]) + ".json"
	return filepath.Join(homeDir, manifestCacheSubdir, name)
}

func saveManifestCache(
	path string,
	raw []byte,
) {
	err := os.MkdirAll(filepath.Dir(path), CacheDirMode)
	if err == nil {
		err = os.WriteFile(path, raw, CacheFileMode)
	}
	if err != nil {
		slog.Warn("discovery: manifest cache not saved", "path", path, "err", err)
	}
}
