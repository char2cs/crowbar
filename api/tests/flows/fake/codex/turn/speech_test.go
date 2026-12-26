package turn_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestSpeechChunking(t *testing.T) {
	long := strings.Repeat("a", 50)
	tests := []struct {
		name       string
		source     string
		prompt     string
		wantDeltas []string
	}{
		{name: "default chunk splits long text", source: "steps: [{do: text, text: " + long + "}]\n", prompt: "go", wantDeltas: []string{long[:24], long[24:48], long[48:]}},
		{name: "negative chunk falls back", source: "steps: [{do: text, text: abc, chunk: -4}]\n", prompt: "go", wantDeltas: []string{"abc"}},
		{name: "chunk of one", source: "steps: [{do: text, text: abc, chunk: 1}]\n", prompt: "go", wantDeltas: []string{"a", "b", "c"}},
		{name: "chunk larger than the text", source: "steps: [{do: text, text: abc, chunk: 99}]\n", prompt: "go", wantDeltas: []string{"abc"}},
		{name: "empty echo streams nothing", source: "steps: [{do: echo}]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			require.Equal(t, tc.wantDeltas, testkit.DeltasOf(r.Turn(tc.prompt)))
		})
	}
}
