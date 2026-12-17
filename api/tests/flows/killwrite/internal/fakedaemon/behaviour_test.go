package fakedaemon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseBehaviour(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   fakeBehaviour
		err    error
	}{
		{name: "only the script name", script: ScriptName},
		{name: "flags switch fields on", script: ScriptName + ScriptSplit + FlagTorn + ScriptSplit + FlagLive, want: fakeBehaviour{Torn: true, Live: true}},
		{name: "unknown flag", script: ScriptName + ScriptSplit + "nonsense", err: errUnknownFlag},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseBehaviour(tc.script)

			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.want, got)
		})
	}
}
