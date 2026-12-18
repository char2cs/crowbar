package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
)

func TestConnectionIgnoresNoise(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{name: "not json", line: "plain text"},
		{name: "blank", line: "   "},
		{name: "notification", line: `{"jsonrpc":"2.0","method":"initialized"}`},
		{name: "response nobody waits for", line: `{"jsonrpc":"2.0","id":"nobody","result":{}}`},
		{name: "numeric response nobody waits for", line: `{"jsonrpc":"2.0","id":99,"result":{}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, "steps: [{do: text, text: hi}]\n")
			r.Write(tc.line)
			r.Begin()
			require.NotEmpty(t, r.Thread)
		})
	}
}

func TestConnectionExitsWithTheScriptsCode(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{name: "default code", source: "steps: [{do: exit}]\n", want: 1},
		{name: "chosen code", source: "steps: [{do: exit, code: 7}]\n", want: 7},
		{name: "zero", source: "steps: [{do: exit, code: 0}]\n", want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			r.StartTurn("go")
			var exit *port.ExitError
			require.ErrorAs(t, r.WaitDone(), &exit)
			require.Equal(t, tc.want, exit.Code)
		})
	}
}

func TestConnectionSlowExit(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantPause []int
	}{
		{name: "exits at once", source: "steps: [{do: text, text: hi, stream: false}]\n"},
		{name: "waits before it exits", source: "steps: [{do: slow-exit, ms: 4000}]\n", wantPause: []int{4000}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			r.Turn("go")
			require.NoError(t, r.Finish())
			require.Equal(t, tc.wantPause, r.Pauses.Recorded())
		})
	}
}
