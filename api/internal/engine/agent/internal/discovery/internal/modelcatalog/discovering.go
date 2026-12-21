package modelcatalog

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog/lookup"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	maxConcurrentProbes = 4
	discoverTTL         = 5 * time.Minute
	discoverCacheSubdir = "model-discover-cache"
)

type discovering struct {
	mu            sync.Mutex
	entries       map[string]entry
	slots         chan struct{}
	probeModels   func(ctx context.Context, d *descriptor.Descriptor, opts spawn.ProbeOptions) ([]modelshape.Shape, error)
	probeManifest func(ctx context.Context, d *descriptor.Descriptor, embedded []byte, home string, policy manifest.Policy) ([]modelshape.Shape, error)
	mapManifest   func(doc manifest.Doc, d *descriptor.Descriptor) []modelshape.Shape
	fingerprint   func(cmd string) string
	policy        func(ctx context.Context) manifest.Policy
	quit          chan struct{}
	inflight      sync.WaitGroup
	closed        bool
}

func New(
	probeModels func(ctx context.Context, d *descriptor.Descriptor, opts spawn.ProbeOptions) ([]modelshape.Shape, error),
	probeManifest func(ctx context.Context, d *descriptor.Descriptor, embedded []byte, home string, policy manifest.Policy) ([]modelshape.Shape, error),
	mapManifest func(doc manifest.Doc, d *descriptor.Descriptor) []modelshape.Shape,
	fingerprint func(cmd string) string,
	policy func(ctx context.Context) manifest.Policy,
) lookup.Discovery {
	c := &discovering{
		entries:     map[string]entry{},
		slots:       make(chan struct{}, maxConcurrentProbes),
		probeModels: probeModels, probeManifest: probeManifest, mapManifest: mapManifest, fingerprint: fingerprint, policy: policy,
		quit: make(chan struct{}),
	}
	return lookup.Discovery{ModelLookup: c, EffortLookup: c, Lifecycle: c}
}

func (c *discovering) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	close(c.quit)
	c.mu.Unlock()
	c.inflight.Wait()
}

func (c *discovering) fork(
	ctx context.Context,
	run func(ctx context.Context),
) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.inflight.Add(1)
	c.mu.Unlock()
	go func() {
		defer c.inflight.Done()
		runCtx, cancel := c.withQuit(ctx)
		defer cancel()
		run(runCtx)
	}()
}

func (c *discovering) withQuit(ctx context.Context) (
	context.Context,
	context.CancelFunc,
) {
	runCtx, cancel := context.WithCancel(ctx)
	go func() {
		select {
		case <-c.quit:
			cancel()
		case <-runCtx.Done():
		}
	}()
	return runCtx, cancel
}

func (c *discovering) Models(id string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.entries[id].models...)
}

func (c *discovering) Efforts(
	id string,
	model string,
) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.entries[id].efforts[model]...)
}

func (c *discovering) DefaultModel(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[id].defaultModel
}

func (c *discovering) DefaultEffort(
	id string,
	model string,
) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[id].defaultEfforts[model]
}

func (c *discovering) Refresh(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
) {
	if !declaresDiscovery(d) {
		return
	}
	c.seedDiscoverFromDisk(d.ID, home)
	c.fork(ctx, func(runCtx context.Context) { c.attemptRefresh(runCtx, d, home) })
}

func (c *discovering) RefreshManifest(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
	embedded []byte,
) {
	if !declaresManifest(d) {
		return
	}
	c.seedManifestFromEmbedded(d, embedded)
	c.fork(ctx, func(runCtx context.Context) { c.attemptManifestRefresh(runCtx, d, home, embedded) })
}

func (c *discovering) seedDiscoverFromDisk(
	id string,
	home string,
) {
	if home == "" || c.resolved(id) {
		return
	}
	found, ok := readDiscoverCache(home, id)
	if !ok {
		return
	}
	c.store(id, found, "")
}

func (c *discovering) seedManifestFromEmbedded(
	d *descriptor.Descriptor,
	embedded []byte,
) {
	if c.resolved(d.ID) {
		return
	}
	doc, ok := manifest.Parse(embedded)
	if !ok {
		return
	}
	c.store(d.ID, c.mapManifest(doc, d), "")
}

func (c *discovering) resolved(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[id].resolved
}

func (c *discovering) attemptRefresh(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
) {
	fp := c.fingerprint(d.Spawn.Cmd)
	timeout := time.Duration(d.Model.Discover.EffectiveTimeoutMS()) * time.Millisecond
	probe := func(
		probeCtx context.Context,
	) (
		[]modelshape.Shape,
		error,
	) {
		return c.probeModels(probeCtx, d, spawn.ProbeOptions{Cwd: home, Env: os.Environ()})
	}
	found, ok := c.run(ctx, d.ID, fp, discoverTTL, timeout, probe)
	if !ok {
		return
	}
	if err := writeDiscoverCache(home, d.ID, found); err != nil {
		slog.Warn("discovery: discover cache not saved", "provider", d.ID, "err", err)
	}
}

func (c *discovering) attemptManifestRefresh(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
	embedded []byte,
) {
	man := d.Model.Manifest
	policy := c.policy(ctx)
	fp := fmt.Sprintf("manifest:%s:%d", man.URL, policy)
	freshFor := time.Duration(man.EffectiveTTLMS()) * time.Millisecond
	timeout := time.Duration(man.EffectiveTimeoutMS()) * time.Millisecond
	probe := func(
		probeCtx context.Context,
	) (
		[]modelshape.Shape,
		error,
	) {
		return c.probeManifest(probeCtx, d, embedded, home, policy)
	}
	c.run(ctx, d.ID, fp, freshFor, timeout, probe)
}

func (c *discovering) run(
	ctx context.Context,
	id string,
	fp string,
	freshFor time.Duration,
	timeout time.Duration,
	probe func(ctx context.Context) ([]modelshape.Shape, error),
) (
	found []modelshape.Shape,
	stored bool,
) {
	if !c.beginRefresh(id, fp, freshFor) {
		return nil, false
	}
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-probeCtx.Done():
		c.markAttempted(id, fp)
		return nil, false
	}
	found, err := probe(probeCtx)
	if err != nil || probeCtx.Err() != nil {
		warnFailed(ctx, id, err)
		c.markAttempted(id, fp)
		return nil, false
	}
	c.store(id, found, fp)
	return found, true
}

func warnFailed(
	ctx context.Context,
	id string,
	err error,
) {
	if err == nil || ctx.Err() != nil {
		return
	}
	slog.Warn("discovery: catalogue refresh failed", "provider", id, "err", err)
}

func (c *discovering) beginRefresh(
	id string,
	fp string,
	freshFor time.Duration,
) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur := c.entries[id]
	fresh := cur.fingerprint == fp && time.Since(cur.fetchedAt) < freshFor
	if cur.refreshing || fresh {
		return false
	}
	cur.refreshing = true
	c.entries[id] = cur
	return true
}

func (c *discovering) markAttempted(
	id string,
	fp string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur := c.entries[id]
	cur.fingerprint = fp
	cur.fetchedAt = time.Now()
	cur.refreshing = false
	c.entries[id] = cur
}

func (c *discovering) store(
	id string,
	found []modelshape.Shape,
	fp string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[id] = newDiscoveryEntry(found, fp)
}

func discoverCachePath(
	home string,
	id string,
) string {
	return filepath.Join(home, discoverCacheSubdir, id+".json")
}

func readDiscoverCache(
	home string,
	id string,
) (
	found []modelshape.Shape,
	ok bool,
) {
	raw, err := os.ReadFile(filepath.Clean(discoverCachePath(home, id)))
	if err != nil {
		return nil, false
	}
	if err := json.Unmarshal(raw, &found); err != nil {
		return nil, false
	}
	return found, true
}

func writeDiscoverCache(
	home string,
	id string,
	found []modelshape.Shape,
) error {
	if home == "" {
		return nil
	}
	raw, err := json.Marshal(found)
	if err != nil {
		return fmt.Errorf("discovery: encode discover cache: %w", err)
	}
	path := discoverCachePath(home, id)
	if err := os.MkdirAll(filepath.Dir(path), manifest.CacheDirMode); err != nil {
		return fmt.Errorf("discovery: discover cache dir: %w", err)
	}
	if err := os.WriteFile(path, raw, manifest.CacheFileMode); err != nil {
		return fmt.Errorf("discovery: write discover cache: %w", err)
	}
	return nil
}

func declaresDiscovery(d *descriptor.Descriptor) bool {
	return d != nil && d.Model != nil && d.Model.Discover != nil
}

func declaresManifest(d *descriptor.Descriptor) bool {
	return d != nil && d.Model != nil && d.Model.Manifest != nil
}
