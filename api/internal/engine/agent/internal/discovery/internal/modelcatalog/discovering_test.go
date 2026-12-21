package modelcatalog_test

import (
	"context"
	"slices"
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

func newCatalog(probeModels probeModelsFunc) lookup.Discovery {
	return modelcatalog.New(
		probeModels,
		noManifest,
		noMapping,
		func(cmd string) string { return cmd },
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
		twoModels,
		remote,
		embeddedMapping,
		func(cmd string) string { return cmd },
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
