package discovery_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
)

func TestManifestDoc_AcceptsAnObjectWithOrWithoutAUsableStamp(t *testing.T) {
	rows := `"providers":{"claude":{"models":[{"id":"a","label":"A","status":"current"}]}}`
	cases := map[string]string{
		"an object with a stamp":                       `{"updatedAt":"2026-01-01T00:00:00Z",` + rows + `}`,
		"an object without a stamp is the oldest copy": `{` + rows + `}`,
		"an unparsable stamp is the oldest copy":       `{"updatedAt":"yesterday",` + rows + `}`,
	}
	for name, embedded := range cases {
		t.Run(name, func(t *testing.T) {
			ids, err := parseEmbedded(t, embedded)

			require.NoError(t, err)
			assert.Equal(t, []string{"a"}, ids)
		})
	}
}

func TestManifestDoc_RejectsWhatIsNotAnObject(t *testing.T) {
	for name, embedded := range map[string]string{"an empty body": ``, "a json array": `[]`, "not json": `<html>`} {
		t.Run(name, func(t *testing.T) {
			_, err := parseEmbedded(t, embedded)

			require.ErrorIs(t, err, discovery.ErrMalformedOutput)
		})
	}
}

func parseEmbedded(
	t *testing.T,
	embedded string,
) (
	ids []string,
	err error,
) {
	t.Helper()
	d, _ := manifestDescriptor(t)
	prober := discovery.NewModelProber(newExecutor(t), realPaths{}, nil)
	found, err := prober.ProbeManifest(context.Background(), d, []byte(embedded), "", discovery.ManifestFetchOff)
	for _, m := range found {
		ids = append(ids, m.ID)
	}
	return ids, err
}

func TestManifestDoc_AnUnstampedRemoteNeverBeatsAStampedBundle(t *testing.T) {
	d, url := manifestDescriptor(t)
	unstamped := []byte(`{"providers":{"claude":{"models":[{"id":"remote","label":"R","status":"current"}]}}}`)
	fetcher := &fakeFetcher{bodies: map[string][]byte{url: unstamped}}

	ids := probeIDs(t, fetcher, d, manifestJSON(1, "bundled"), t.TempDir(), discovery.ManifestFetchOn)

	assert.Equal(t, []string{"bundled"}, ids)
}
