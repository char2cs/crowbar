package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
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
			r := start(t, tc.source)
			r.begin()
			failure := completion(r.turn("go"))["error"]
			require.Equal(t, "why", at(failure, "message"))
			require.Equal(t, tc.wantInfo, at(failure, "codexErrorInfo"))
		})
	}
}
