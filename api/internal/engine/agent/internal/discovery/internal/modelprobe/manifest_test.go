package modelprobe_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const manifestEpoch = "2026-01-01T00:00:00Z"

type fakeFetcher struct {
	mu     sync.Mutex
	bodies map[string][]byte
	urls   []string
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
	f.urls = append(f.urls, url)
	body, ok := f.bodies[url]
	if !ok {
		return nil, fmt.Errorf("manifest fetch: status %d", 404)
	}
	return body, nil
}

func (f *fakeFetcher) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.urls)
}

func manifestJSON(
	hours int,
	ids ...string,
) []byte {
	epoch, _ := time.Parse(time.RFC3339, manifestEpoch)
	rows := ""
	for i, id := range ids {
		if i > 0 {
			rows += ","
		}
		rows += fmt.Sprintf(`{"id":%q,"label":%q,"status":"current","efforts":["low"]}`, id, id)
	}
	stamp := epoch.Add(time.Duration(hours) * time.Hour).Format(time.RFC3339)
	return []byte(fmt.Sprintf(`{"updatedAt":%q,"providers":{"claude":{"models":[%s]}}}`, stamp, rows))
}

func manifestDescriptor(t *testing.T) (
	*descriptor.Descriptor,
	string,
) {
	t.Helper()
	d := loadDescriptor(t, "claude")
	d.Model.Manifest.URL = "https://example.test/old/model-manifest.json"
	return d, d.Model.Manifest.URL
}

func probeIDs(
	t *testing.T,
	fetcher modelprobe.ManifestFetcher,
	d *descriptor.Descriptor,
	embedded []byte,
	home string,
	policy modelprobe.ManifestPolicy,
) (
	ids []string,
) {
	t.Helper()
	prober := modelprobe.NewModelProber(newExecutor(t), realPaths(), fetcher)
	found, err := prober.ProbeManifest(context.Background(), d, embedded, home, policy)
	require.NoError(t, err)
	ids = make([]string, len(found))
	for i, m := range found {
		ids[i] = m.ID
	}
	return ids
}

func TestProber_ProbeManifest_MapsTheEmbeddedCopy(t *testing.T) {
	d, _ := manifestDescriptor(t)

	ids := probeIDs(t, &fakeFetcher{}, d, manifestJSON(1, "a", "b"), "", modelprobe.ManifestFetchOff)

	assert.Equal(t, []string{"a", "b"}, ids)
}

func TestProber_ProbeManifest_KeepWhenDropsNonCurrentRows(t *testing.T) {
	d, _ := manifestDescriptor(t)
	embedded := []byte(`{"updatedAt":"` + manifestEpoch + `","providers":{"claude":{"models":[` +
		`{"id":"a","label":"A","status":"current"},{"id":"b","label":"B","status":"deprecated"}]}}}`)

	ids := probeIDs(t, &fakeFetcher{}, d, embedded, "", modelprobe.ManifestFetchOff)

	assert.Equal(t, []string{"a"}, ids)
}

func TestProber_ProbeManifest_Errors(t *testing.T) {
	d, _ := manifestDescriptor(t)
	prober := modelprobe.NewModelProber(newExecutor(t), realPaths(), &fakeFetcher{})
	cases := []struct {
		name     string
		d        *descriptor.Descriptor
		embedded []byte
		want     error
	}{
		{"no descriptor", nil, []byte(`{}`), probecmd.ErrUnsupported},
		{"no manifest block", loadDescriptor(t, "codex"), []byte(`{}`), probecmd.ErrUnsupported},
		{"malformed embedded copy", d, []byte("not json"), probecmd.ErrMalformedOutput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := prober.ProbeManifest(context.Background(), tc.d, tc.embedded, "", modelprobe.ManifestFetchOff)

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestProber_ProbeManifest_RemoteVersusEmbedded(t *testing.T) {
	cases := []struct {
		name     string
		embedded int
		remote   int
		want     []string
	}{
		{"a newer remote wins", 1, 2, []string{"remote"}},
		{"an older remote never overrides", 2, 1, []string{"bundled"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, url := manifestDescriptor(t)
			fetcher := &fakeFetcher{bodies: map[string][]byte{url: manifestJSON(tc.remote, "remote")}}

			ids := probeIDs(t, fetcher, d, manifestJSON(tc.embedded, "bundled"), t.TempDir(), modelprobe.ManifestFetchOn)

			assert.Equal(t, tc.want, ids)
		})
	}
}

func TestProber_ProbeManifest_SwitchOffNeverFetches(t *testing.T) {
	d, url := manifestDescriptor(t)
	fetcher := &fakeFetcher{bodies: map[string][]byte{url: manifestJSON(9, "remote")}}

	ids := probeIDs(t, fetcher, d, manifestJSON(1, "bundled"), t.TempDir(), modelprobe.ManifestFetchOff)

	assert.Equal(t, []string{"bundled"}, ids)
	assert.Zero(t, fetcher.count())
}

func TestProber_ProbeManifest_AFailedFetchKeepsTheNewerOfEmbeddedAndDisk(t *testing.T) {
	cases := []struct {
		name     string
		embedded int
		cached   int
		want     []string
	}{
		{"disk newer than the bundle", 1, 3, []string{"cached"}},
		{"bundle newer than the disk", 5, 3, []string{"bundled"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			d, url := manifestDescriptor(t)
			warm := &fakeFetcher{bodies: map[string][]byte{url: manifestJSON(tc.cached, "cached")}}
			probeIDs(t, warm, d, manifestJSON(0, "bundled"), home, modelprobe.ManifestFetchOn)
			gone := &fakeFetcher{}

			ids := probeIDs(t, gone, d, manifestJSON(tc.embedded, "bundled"), home, modelprobe.ManifestFetchOn)

			assert.Equal(t, tc.want, ids)
			assert.Equal(t, 1, gone.count(), "the old URL was asked and answered 404")
		})
	}
}

func TestProber_ProbeManifest_AMalformedFetchIsIgnored(t *testing.T) {
	d, url := manifestDescriptor(t)
	fetcher := &fakeFetcher{bodies: map[string][]byte{url: []byte("<html>")}}

	ids := probeIDs(t, fetcher, d, manifestJSON(1, "bundled"), t.TempDir(), modelprobe.ManifestFetchOn)

	assert.Equal(t, []string{"bundled"}, ids)
}

func loadDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}
