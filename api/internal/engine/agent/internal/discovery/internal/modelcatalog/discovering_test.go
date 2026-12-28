package modelcatalog_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelcatalog/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	awaitFor  = 5 * time.Second
	awaitTick = 5 * time.Millisecond
)

func discovering() *descriptor.Descriptor {
	return &descriptor.Descriptor{
		ID:    "codex",
		Model: &descriptor.ModelSpec{Discover: &descriptor.ModelDiscoverSpec{}},
	}
}

type probeModelsFunc func(
	ctx context.Context,
	d *descriptor.Descriptor,
	opts spawn.ProbeOptions,
) (
	[]modelshape.Shape,
	error,
)

type probeManifestFunc func(
	ctx context.Context,
	d *descriptor.Descriptor,
	embedded []byte,
	home string,
	policy manifest.Policy,
) (
	[]modelshape.Shape,
	error,
)

func noManifest(
	context.Context,
	*descriptor.Descriptor,
	[]byte,
	string,
	manifest.Policy,
) (
	[]modelshape.Shape,
	error,
) {
	return nil, nil
}

func noMapping(
	manifest.Doc,
	*descriptor.Descriptor,
) []modelshape.Shape {
	return nil
}

func embeddedMapping(
	manifest.Doc,
	*descriptor.Descriptor,
) []modelshape.Shape {
	return []modelshape.Shape{{ID: "embedded"}}
}

type funcProber struct {
	models   probeModelsFunc
	manifest probeManifestFunc
	mapping  mapManifestFunc
}

type mapManifestFunc func(
	manifest.Doc,
	*descriptor.Descriptor,
) []modelshape.Shape

func (p funcProber) MapManifestDoc(
	doc manifest.Doc,
	d *descriptor.Descriptor,
) []modelshape.Shape {
	return p.mapping(doc, d)
}

func (p funcProber) Fingerprint(
	cmd string,
) string {
	return cmd
}

func (p funcProber) Probe(
	ctx context.Context,
	d *descriptor.Descriptor,
	opts spawn.ProbeOptions,
) (
	[]modelshape.Shape,
	error,
) {
	return p.models(ctx, d, opts)
}

func (p funcProber) ProbeManifest(
	ctx context.Context,
	d *descriptor.Descriptor,
	embedded []byte,
	home string,
	policy manifest.Policy,
) (
	[]modelshape.Shape,
	error,
) {
	return p.manifest(ctx, d, embedded, home, policy)
}

func newCatalog(probeModels probeModelsFunc) lookup.Discovery {
	return modelcatalog.New(
		funcProber{models: probeModels, manifest: noManifest, mapping: noMapping},
		func(context.Context) manifest.Policy { return manifest.FetchOff },
	)
}

func twoModels(
	context.Context,
	*descriptor.Descriptor,
	spawn.ProbeOptions,
) (
	[]modelshape.Shape,
	error,
) {
	return []modelshape.Shape{
		{ID: "m1", Efforts: []string{"low", "high"}, DefaultEffort: "low"},
		{ID: "m2"},
	}, nil
}

func awaitModels(
	t *testing.T,
	d lookup.Discovery,
	want []string,
) {
	t.Helper()
	require.Eventually(t, func() bool { return slices.Equal(d.Models("codex"), want) }, awaitFor, awaitTick)
}

func TestDiscovering_RefreshStoresTheProbeResult(t *testing.T) {
	d := newCatalog(twoModels)

	d.Refresh(context.Background(), discovering(), t.TempDir())
	awaitModels(t, d, []string{"m1", "m2"})
	d.Close()

	assert.Equal(t, []string{"low", "high"}, d.Efforts("codex", "m1"))
	assert.Equal(t, "low", d.DefaultEffort("codex", "m1"))
	assert.Empty(t, d.Models("unknown"))
}

func TestDiscovering_ADescriptorWithoutADiscoverBlockIsIgnored(t *testing.T) {
	calls := make(chan struct{}, 1)
	d := newCatalog(func(
		ctx context.Context,
		desc *descriptor.Descriptor,
		opts spawn.ProbeOptions,
	) (
		[]modelshape.Shape,
		error,
	) {
		calls <- struct{}{}
		return twoModels(ctx, desc, opts)
	})

	d.Refresh(context.Background(), &descriptor.Descriptor{ID: "codex"}, t.TempDir())
	d.Close()

	assert.Empty(t, calls)
	assert.Empty(t, d.Models("codex"))
}

func TestDiscovering_CloseIsIdempotentAndStopsNewRefreshes(t *testing.T) {
	d := newCatalog(twoModels)

	d.Close()
	d.Close()
	d.Refresh(context.Background(), discovering(), t.TempDir())

	assert.Empty(t, d.Models("codex"))
}

func TestDiscovering_RefreshManifestSeedsTheEmbeddedCopy(t *testing.T) {
	var remote probeManifestFunc = func(
		context.Context,
		*descriptor.Descriptor,
		[]byte,
		string,
		manifest.Policy,
	) (
		[]modelshape.Shape,
		error,
	) {
		return []modelshape.Shape{{ID: "remote"}}, nil
	}
	d := modelcatalog.New(
		funcProber{models: twoModels, manifest: remote, mapping: embeddedMapping},
		func(context.Context) manifest.Policy { return manifest.FetchOn },
	)
	manifestDescriptor := &descriptor.Descriptor{
		ID:    "codex",
		Model: &descriptor.ModelSpec{Manifest: &descriptor.ModelManifestSpec{URL: "https://example.test/m.json"}},
	}

	d.RefreshManifest(context.Background(), manifestDescriptor, t.TempDir(), []byte(`{"updatedAt":"2026-01-01T00:00:00Z"}`))
	awaitModels(t, d, []string{"remote"})
	d.Close()
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (
	int,
	error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func failingProbe(err error) probeModelsFunc {
	return func(
		context.Context,
		*descriptor.Descriptor,
		spawn.ProbeOptions,
	) (
		[]modelshape.Shape,
		error,
	) {
		return nil, err
	}
}

func TestDiscovering_RefreshDoesNotBlockTheCaller(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	d := newCatalog(func(
		ctx context.Context,
		desc *descriptor.Descriptor,
		opts spawn.ProbeOptions,
	) (
		[]modelshape.Shape,
		error,
	) {
		close(started)
		<-release
		return twoModels(ctx, desc, opts)
	})

	d.Refresh(context.Background(), discovering(), t.TempDir())
	<-started
	assert.Empty(t, d.Models("codex"))
	close(release)

	awaitModels(t, d, []string{"m1", "m2"})
	d.Close()
}

func TestDiscovering_AFailedProbeLogsOnceNamingTheProvider(t *testing.T) {
	buf := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	d := newCatalog(failingProbe(errors.New("deadline exceeded")))

	d.Refresh(context.Background(), discovering(), t.TempDir())
	require.Eventually(t, func() bool { return buf.String() != "" }, awaitFor, awaitTick)
	d.Close()

	assert.Equal(t, 1, strings.Count(buf.String(), "level=WARN"))
	assert.Contains(t, buf.String(), "provider=codex")
	assert.Contains(t, buf.String(), "deadline exceeded")
}

func TestDiscovering_AFailedProbeAfterADiskSeedKeepsTheCatalogue(t *testing.T) {
	home := t.TempDir()
	first := newCatalog(twoModels)
	first.Refresh(context.Background(), discovering(), home)
	awaitModels(t, first, []string{"m1", "m2"})
	cached := filepath.Join(home, "model-discover-cache", "codex.json")
	require.Eventually(t, func() bool { _, err := os.Stat(cached); return err == nil }, awaitFor, awaitTick)
	first.Close()
	second := newCatalog(failingProbe(errors.New("offline")))

	second.Refresh(context.Background(), discovering(), home)
	second.Close()

	assert.Equal(t, []string{"m1", "m2"}, second.Models("codex"))
}

func TestDiscovering_ACancelledLifecycleStoresNothing(t *testing.T) {
	home := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	d := newCatalog(twoModels)
	cancel()

	d.Refresh(ctx, discovering(), home)
	d.Close()

	assert.Empty(t, d.Models("codex"))
	_, err := os.Stat(filepath.Join(home, "model-discover-cache", "codex.json"))
	assert.True(t, os.IsNotExist(err))
}

func TestDiscovering_RefreshIgnoresDescriptorsThatDeclareNothing(t *testing.T) {
	d := newCatalog(twoModels)

	d.Refresh(context.Background(), nil, t.TempDir())
	d.RefreshManifest(context.Background(), nil, t.TempDir(), nil)
	d.RefreshManifest(context.Background(), discovering(), t.TempDir(), nil)
	d.Close()

	assert.Empty(t, d.Models("codex"))
}

func TestDiscovering_RefreshManifestWithTheSwitchOffSeedsOnlyTheEmbeddedCopy(t *testing.T) {
	var got manifest.Policy
	var calls sync.WaitGroup
	calls.Add(1)
	d := modelcatalog.New(
		funcProber{models: twoModels, manifest: func(
			_ context.Context,
			_ *descriptor.Descriptor,
			_ []byte,
			_ string,
			policy manifest.Policy,
		) (
			[]modelshape.Shape,
			error,
		) {
			got = policy
			calls.Done()
			return []modelshape.Shape{{ID: "bundled"}}, nil
		}, mapping: func(
			manifest.Doc,
			*descriptor.Descriptor,
		) []modelshape.Shape {
			return []modelshape.Shape{{ID: "bundled"}}
		}},
		func(context.Context) manifest.Policy { return manifest.FetchOff },
	)
	desc := &descriptor.Descriptor{
		ID:    "codex",
		Model: &descriptor.ModelSpec{Manifest: &descriptor.ModelManifestSpec{URL: "https://example.test/m.json"}},
	}

	d.RefreshManifest(context.Background(), desc, t.TempDir(), []byte(`{"updatedAt":"2026-01-01T00:00:00Z"}`))
	assert.Equal(t, []string{"bundled"}, d.Models("codex"))
	calls.Wait()
	d.Close()

	assert.Equal(t, manifest.FetchOff, got)
}

func TestDiscovering_ModelsEffortsAndDefaultsComeFromTheStoredCatalogue(t *testing.T) {
	d := newCatalog(func(
		context.Context,
		*descriptor.Descriptor,
		spawn.ProbeOptions,
	) (
		[]modelshape.Shape,
		error,
	) {
		return []modelshape.Shape{
			{ID: "a", Efforts: []string{"low", "high"}, DefaultEffort: "high"},
			{ID: "b", Efforts: []string{"high", "max"}, Default: true},
		}, nil
	})

	d.Refresh(context.Background(), discovering(), t.TempDir())
	awaitModels(t, d, []string{"a", "b"})
	d.Close()

	assert.Equal(t, []string{"low", "high", "max"}, d.Efforts("codex", ""))
	assert.Equal(t, []string{"high", "max"}, d.Efforts("codex", "b"))
	assert.Equal(t, "high", d.DefaultEffort("codex", "a"))
	assert.Equal(t, "b", d.DefaultModel("codex"))
}

func TestDiscovering_ForgetDropsTheCatalogueAndItsCacheSoTheNextRefreshProbesAgain(t *testing.T) {
	home := t.TempDir()
	cached := filepath.Join(home, "model-discover-cache", "codex.json")
	var probes atomic.Int32
	d := newCatalog(func(
		ctx context.Context,
		found *descriptor.Descriptor,
		opts spawn.ProbeOptions,
	) (
		[]modelshape.Shape,
		error,
	) {
		if probes.Add(1) == 1 {
			return twoModels(ctx, found, opts)
		}
		return []modelshape.Shape{{ID: "m3"}}, nil
	})
	d.Refresh(context.Background(), discovering(), home)
	awaitModels(t, d, []string{"m1", "m2"})
	require.Eventually(t, func() bool { _, err := os.Stat(cached); return err == nil }, awaitFor, awaitTick)

	require.NoError(t, d.Forget("codex", home))

	assert.Empty(t, d.Models("codex"))
	assert.NoFileExists(t, cached)
	d.Refresh(context.Background(), discovering(), home)
	awaitModels(t, d, []string{"m3"})
	d.Close()
}

func TestDiscovering_ForgettingWhatWasNeverDiscoveredIsNotAFailure(t *testing.T) {
	d := newCatalog(twoModels)

	require.NoError(t, d.Forget("nope", t.TempDir()))
	require.NoError(t, d.Forget("nope", ""))
}
