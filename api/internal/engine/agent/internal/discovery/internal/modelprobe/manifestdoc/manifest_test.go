package manifestdoc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
)

func TestManifestCache_ARemoteVersusTheEmbeddedCopy(t *testing.T) {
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

			ids := probeIDs(t, fetcher, d, manifestJSON(tc.embedded, "bundled"), t.TempDir(), manifest.FetchOn)

			assert.Equal(t, tc.want, ids)
		})
	}
}

func TestManifestCache_AFailedFetchKeepsTheNewerOfEmbeddedAndDisk(t *testing.T) {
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
			probeIDs(t, warm, d, manifestJSON(0, "bundled"), home, manifest.FetchOn)
			gone := &fakeFetcher{}

			ids := probeIDs(t, gone, d, manifestJSON(tc.embedded, "bundled"), home, manifest.FetchOn)

			assert.Equal(t, tc.want, ids)
			assert.Equal(t, 1, gone.count(), "the old URL was asked and answered 404")
		})
	}
}
