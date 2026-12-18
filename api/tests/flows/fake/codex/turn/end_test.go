package turn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestTurnEndFailureInfo(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantInfo any
	}{
		{name: "no kind", source: "steps: [{do: fail, reason: why}]\n", wantInfo: nil},
		{name: "http status", source: "steps: [{do: fail, reason: why, kind: '429'}]\n", wantInfo: map[string]any{"httpConnectionFailed": map[string]any{"httpStatusCode": float64(429)}}},
		{name: "named kind", source: "steps: [{do: fail, reason: why, kind: serverOverloaded}]\n", wantInfo: "serverOverloaded"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			failure := testkit.Completion(r.Turn("go"))["error"]
			require.Equal(t, "why", shape.At(failure, "message"))
			require.Equal(t, tc.wantInfo, shape.At(failure, "codexErrorInfo"))
		})
	}
}
