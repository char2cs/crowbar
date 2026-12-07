package migrate

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func explaining(
	words string,
) func(error) (string, bool) {
	return func(error) (
		string,
		bool,
	) {
		return words, words != ""
	}
}

func TestOptions_DefaultsProbeTheRealSystem(t *testing.T) {
	opts := Options{}.withDefaults()

	assert.WithinDuration(t, time.Now(), opts.Clock(), time.Minute)
	free, err := opts.FreeBytes(t.TempDir())
	require.NoError(t, err)
	assert.NotZero(t, free)
	assert.Same(t, slog.Default(), opts.Log)
}

func TestOptions_Plain(t *testing.T) {
	tests := []struct {
		name    string
		explain func(error) (string, bool)
		want    string
	}{
		{name: "no explainer keeps the error", want: "raw"},
		{name: "an explainer that knows the error rewords it", explain: explaining("in plain words"), want: "in plain words"},
		{name: "an explainer that does not know it keeps the error", explain: explaining(""), want: "raw"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{Explain: tc.explain}.withDefaults()

			assert.EqualError(t, opts.plain(errors.New("raw")), tc.want)
		})
	}
}
