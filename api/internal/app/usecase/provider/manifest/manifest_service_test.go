package manifest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/manifest"
)

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	manifest bool
	err      error
}

func (f *fakeEngine) ManifestFetch(
	_ context.Context,
) (
	enabled bool,
	err error,
) {
	return f.manifest, f.err
}

func (f *fakeEngine) EnableManifestFetch(
	_ context.Context,
) error {
	f.manifest = true
	return f.err
}

func (f *fakeEngine) DisableManifestFetch(
	_ context.Context,
) error {
	f.manifest = false
	return f.err
}

func TestReadsMapToTheEngine(t *testing.T) {
	t.Parallel()

	enabled, err := manifest.New(&fakeEngine{manifest: true}).ManifestFetch(t.Context())

	require.NoError(t, err)
	assert.True(t, enabled)
}

func TestWritesMapToTheEngine(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{manifest: true}
	service := manifest.New(engine)

	require.NoError(t, service.DisableManifestFetch(t.Context()))
	disabled := engine.manifest
	require.NoError(t, service.EnableManifestFetch(t.Context()))

	assert.False(t, disabled)
	assert.True(t, engine.manifest)
}

func TestEngineErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(manifest.Manifest) error
	}{
		{name: "manifest", call: func(m manifest.Manifest) error { _, err := m.ManifestFetch(t.Context()); return err }},
		{name: "enable manifest", call: func(m manifest.Manifest) error { return m.EnableManifestFetch(t.Context()) }},
		{name: "disable manifest", call: func(m manifest.Manifest) error { return m.DisableManifestFetch(t.Context()) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, tc.call(manifest.New(&fakeEngine{err: errEngine})), errEngine)
		})
	}
}
