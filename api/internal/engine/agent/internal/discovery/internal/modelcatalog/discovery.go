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

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/manifestfetch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	maxConcurrentProbes = 4
	discoverTTL         = 5 * time.Minute
	discoverCacheSubdir = "model-discover-cache"
)

type Discovery struct {
	mu       sync.Mutex
	entries  map[string]discoveryEntry
	slots    chan struct{}
	prober   *modelprobe.ModelProber
	fetch    *manifestfetch.ManifestFetch
	quit     chan struct{}
	inflight sync.WaitGroup
	closed   bool
}

func New(
	prober *modelprobe.ModelProber,
	fetch *manifestfetch.ManifestFetch,
) *Discovery {
	return &Discovery{
		entries: map[string]discoveryEntry{},
		slots:   make(chan struct{}, maxConcurrentProbes),
		prober:  prober,
		fetch:   fetch,
		quit:    make(chan struct{}),
	}
}

func (c *Discovery) Close() {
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

func (c *Discovery) fork(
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

func (c *Discovery) withQuit(ctx context.Context) (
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

func (c *Discovery) Models(id string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.entries[id].models...)
}

func (c *Discovery) Efforts(
	id string,
	model string,
) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.entries[id].efforts[model]...)
}

func (c *Discovery) DefaultModel(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[id].defaultModel
}

func (c *Discovery) DefaultEffort(
	id string,
	model string,
) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[id].defaultEfforts[model]
}

func (c *Discovery) Refresh(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
) {
	if !modelprobe.DeclaresDiscovery(d) {
		return
	}
	c.seedDiscoverFromDisk(d.ID, home)
	c.fork(ctx, func(runCtx context.Context) { c.attemptRefresh(runCtx, d, home) })
}

func (c *Discovery) RefreshManifest(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
	embedded []byte,
) {
	if !modelprobe.DeclaresManifest(d) {
		return
	}
	c.seedManifestFromEmbedded(d, embedded)
	c.fork(ctx, func(runCtx context.Context) { c.attemptManifestRefresh(runCtx, d, home, embedded) })
}

func (c *Discovery) seedDiscoverFromDisk(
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

func (c *Discovery) seedManifestFromEmbedded(
	d *descriptor.Descriptor,
	embedded []byte,
) {
	if c.resolved(d.ID) {
		return
	}
	doc, ok := modelprobe.ParseManifestDoc(embedded)
	if !ok {
		return
	}
	c.store(d.ID, c.prober.MapManifestDoc(doc, d), "")
}

func (c *Discovery) resolved(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[id].resolved
}

func (c *Discovery) attemptRefresh(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
) {
	fp := c.prober.Fingerprint(d.Spawn.Cmd)
	timeout := time.Duration(d.Model.Discover.EffectiveTimeoutMS()) * time.Millisecond
	probe := func(
		probeCtx context.Context,
	) (
		[]modelshape.Model,
		error,
	) {
		return c.prober.Probe(probeCtx, d, probecmd.ModelProbeOptions{Cwd: home, Env: os.Environ()})
	}
	found, ok := c.run(ctx, d.ID, fp, discoverTTL, timeout, probe)
	if !ok {
		return
	}
	if err := writeDiscoverCache(home, d.ID, found); err != nil {
		slog.Warn("discovery: discover cache not saved", "provider", d.ID, "err", err)
	}
}

func (c *Discovery) attemptManifestRefresh(
	ctx context.Context,
	d *descriptor.Descriptor,
	home string,
	embedded []byte,
) {
	man := d.Model.Manifest
	policy := c.fetch.Policy(ctx)
	fp := fmt.Sprintf("manifest:%s:%d", man.URL, policy)
	freshFor := time.Duration(man.EffectiveTTLMS()) * time.Millisecond
	timeout := time.Duration(man.EffectiveTimeoutMS()) * time.Millisecond
	probe := func(
		probeCtx context.Context,
	) (
		[]modelshape.Model,
		error,
	) {
		return c.prober.ProbeManifest(probeCtx, d, embedded, home, policy)
	}
	c.run(ctx, d.ID, fp, freshFor, timeout, probe)
}

func (c *Discovery) run(
	ctx context.Context,
	id string,
	fp string,
	freshFor time.Duration,
	timeout time.Duration,
	probe func(ctx context.Context) ([]modelshape.Model, error),
) (
	found []modelshape.Model,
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

func (c *Discovery) beginRefresh(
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

func (c *Discovery) markAttempted(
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

func (c *Discovery) store(
	id string,
	found []modelshape.Model,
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
	found []modelshape.Model,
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
	found []modelshape.Model,
) error {
	if home == "" {
		return nil
	}
	raw, err := json.Marshal(found)
	if err != nil {
		return fmt.Errorf("discovery: encode discover cache: %w", err)
	}
	path := discoverCachePath(home, id)
	if err := os.MkdirAll(filepath.Dir(path), modelprobe.CacheDirMode); err != nil {
		return fmt.Errorf("discovery: discover cache dir: %w", err)
	}
	if err := os.WriteFile(path, raw, modelprobe.CacheFileMode); err != nil {
		return fmt.Errorf("discovery: write discover cache: %w", err)
	}
	return nil
}
