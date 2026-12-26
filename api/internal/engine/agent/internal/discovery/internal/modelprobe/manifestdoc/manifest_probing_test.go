package manifestdoc_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe/manifestdoc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"
)

const manifestEpoch = "2026-01-01T00:00:00Z"

type fakeFetcher struct {
	mu     sync.Mutex
	bodies map[string][]byte
	calls  int
}

func (f *fakeFetcher) Fetch(
	_ context.Context,
	url string,
) (
	[]byte,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	body, ok := f.bodies[url]
	if !ok {
		return nil, fmt.Errorf("status 404")
	}
	return body, nil
}

func (f *fakeFetcher) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func manifestJSON(
	hours int,
	ids ...string,
) []byte {
	epoch, _ := time.Parse(time.RFC3339, manifestEpoch)
	rows := make([]string, len(ids))
	for i, id := range ids {
		rows[i] = fmt.Sprintf(`{"id":%q,"label":%q,"status":"current"}`, id, id)
	}
	stamp := epoch.Add(time.Duration(hours) * time.Hour).Format(time.RFC3339)
	return []byte(fmt.Sprintf(`{"updatedAt":%q,"providers":{"claude":{"models":[%s]}}}`, stamp, strings.Join(rows, ",")))
}

func selectModels(
	values []any,
	_ string,
) []any {
	root, _ := values[0].(map[string]any)
	providers, _ := root["providers"].(map[string]any)
	claude, _ := providers["claude"].(map[string]any)
	models, _ := claude["models"].([]any)
	return models
}

func mapRows(
	rows []any,
	mapping modelshape.ItemMapping,
) (
	out []modelshape.Shape,
) {
	for _, row := range rows {
		fields, _ := row.(map[string]any)
		if m := mapping.KeepWhen; m != nil && fields[m.Field] != m.Equals {
			continue
		}
		id, _ := fields["id"].(string)
		out = append(out, modelshape.Shape{ID: id})
	}
	return out
}

func manifestDescriptor(t *testing.T) (
	*descriptor.Descriptor,
	string,
) {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), "claude", nil)
	require.NoError(t, err)
	d.Model.Manifest.URL = "https://example.test/old/model-manifest.json"
	return d, d.Model.Manifest.URL
}

func newManifests(fetcher manifestdoc.ManifestFetcher) manifestdoc.Manifests {
	return manifestdoc.NewManifests(modelshape.Paths{Select: selectModels}, fetcher, mapRows)
}

func probeIDs(
	t *testing.T,
	fetcher manifestdoc.ManifestFetcher,
	d *descriptor.Descriptor,
	embedded []byte,
	home string,
	policy manifest.Policy,
) (
	ids []string,
) {
	t.Helper()
	found, err := newManifests(fetcher).ProbeManifest(context.Background(), d, embedded, home, policy)
	require.NoError(t, err)
	ids = make([]string, len(found))
	for i, m := range found {
		ids[i] = m.ID
	}
	return ids
}

func TestManifestProbing_MapsTheEmbeddedCopy(t *testing.T) {
	d, _ := manifestDescriptor(t)

	ids := probeIDs(t, &fakeFetcher{}, d, manifestJSON(1, "a", "b"), "", manifest.FetchOff)

	assert.Equal(t, []string{"a", "b"}, ids)
}

func TestManifestProbing_KeepWhenDropsNonCurrentRows(t *testing.T) {
	d, _ := manifestDescriptor(t)
	embedded := []byte(`{"updatedAt":"` + manifestEpoch + `","providers":{"claude":{"models":[` +
		`{"id":"a","label":"A","status":"current"},{"id":"b","label":"B","status":"deprecated"}]}}}`)

	ids := probeIDs(t, &fakeFetcher{}, d, embedded, "", manifest.FetchOff)

	assert.Equal(t, []string{"a"}, ids)
}

func TestManifestProbing_Errors(t *testing.T) {
	d, _ := manifestDescriptor(t)
	codex, err := descriptor.New("").Get(context.Background(), "codex", nil)
	require.NoError(t, err)
	manifests := newManifests(&fakeFetcher{})
	cases := []struct {
		name     string
		d        *descriptor.Descriptor
		embedded []byte
		want     error
	}{
		{"no descriptor", nil, []byte(`{}`), probe.ErrUnsupported},
		{"no manifest block", codex, []byte(`{}`), probe.ErrUnsupported},
		{"malformed embedded copy", d, []byte("not json"), probe.ErrMalformedOutput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := manifests.ProbeManifest(context.Background(), tc.d, tc.embedded, "", manifest.FetchOff)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestManifestProbing_SwitchOffNeverFetches(t *testing.T) {
	d, url := manifestDescriptor(t)
	fetcher := &fakeFetcher{bodies: map[string][]byte{url: manifestJSON(9, "remote")}}

	ids := probeIDs(t, fetcher, d, manifestJSON(1, "bundled"), t.TempDir(), manifest.FetchOff)

	assert.Equal(t, []string{"bundled"}, ids)
	assert.Zero(t, fetcher.count())
}

func TestManifestProbing_AMalformedFetchIsIgnored(t *testing.T) {
	d, url := manifestDescriptor(t)
	fetcher := &fakeFetcher{bodies: map[string][]byte{url: []byte("<html>")}}

	ids := probeIDs(t, fetcher, d, manifestJSON(1, "bundled"), t.TempDir(), manifest.FetchOn)

	assert.Equal(t, []string{"bundled"}, ids)
}

func TestManifestProbing_AnUnstampedRemoteNeverBeatsAStampedBundle(t *testing.T) {
	d, url := manifestDescriptor(t)
	unstamped := []byte(`{"providers":{"claude":{"models":[{"id":"remote","label":"R","status":"current"}]}}}`)
	fetcher := &fakeFetcher{bodies: map[string][]byte{url: unstamped}}

	ids := probeIDs(t, fetcher, d, manifestJSON(1, "bundled"), t.TempDir(), manifest.FetchOn)

	assert.Equal(t, []string{"bundled"}, ids)
}
