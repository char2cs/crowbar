package manifest_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse_AnObjectCarriesItsStamp(t *testing.T) {
	doc, ok := manifest.Parse([]byte(`{"updatedAt":"2026-01-01T00:00:00Z","k":1}`))

	require.True(t, ok)
	assert.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), doc.UpdatedAt())
	assert.Equal(t, map[string]any{"updatedAt": "2026-01-01T00:00:00Z", "k": float64(1)}, doc.Root())
}

func TestParse_AMissingOrUnparsableStampIsTheOldestCopy(t *testing.T) {
	for _, raw := range []string{`{}`, `{"updatedAt":"yesterday"}`} {
		doc, ok := manifest.Parse([]byte(raw))

		require.True(t, ok, raw)
		assert.True(t, doc.UpdatedAt().IsZero(), raw)
	}
}

func TestParse_RejectsWhatIsNotAnObject(t *testing.T) {
	for _, raw := range []string{``, `[]`, `<html>`} {
		_, ok := manifest.Parse([]byte(raw))

		assert.False(t, ok, raw)
	}
}
