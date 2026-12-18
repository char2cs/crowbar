package flags_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   flags.Set
		err    error
	}{
		{name: "only the script name", script: flags.ScriptName},
		{name: "flags switch fields on", script: flags.ScriptName + flags.ScriptSplit + flags.Torn + flags.ScriptSplit + flags.Live, want: flags.Set{Torn: true, Live: true}},
		{name: "unknown flag", script: flags.ScriptName + flags.ScriptSplit + "nonsense", err: flags.ErrUnknown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := flags.Parse(tc.script)

			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.want, got)
		})
	}
}
